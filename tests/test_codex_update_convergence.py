#!/usr/bin/env python3
"""Behavioral tests for the single-pass Codex update convergence helper."""

from __future__ import annotations

import argparse
import errno
import hashlib
import importlib.util
import json
import os
from pathlib import Path
import shutil
import subprocess
import sys
import tempfile
import tomllib
import unittest
from unittest import mock


ROOT = Path(__file__).resolve().parents[1]
PLUGIN = ROOT / "plugins/team-harness"
CONVERGE_SOURCE = PLUGIN / "skills/update/scripts/converge.py"
PLUGIN_VERSION = json.loads((PLUGIN / ".codex-plugin/plugin.json").read_text(encoding="utf-8"))["version"]


def load_converge():
    spec = importlib.util.spec_from_file_location("test_converge", CONVERGE_SOURCE)
    assert spec is not None and spec.loader is not None
    module = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(module)
    return module


CONVERGE = load_converge()
CODEX_BIN = str(Path(sys.executable).resolve())


class FakeCodex:
    def __init__(self, *, mcp: object | None = None) -> None:
        self.mcp = [] if mcp is None else mcp
        self.calls: list[tuple[str, ...]] = []

    def __call__(self, argv: list[str]) -> str:
        call = tuple(argv)
        self.calls.append(call)
        if call == (CODEX_BIN, "mcp", "list", "--json"):
            return json.dumps(self.mcp)
        raise AssertionError(f"unexpected native call: {call}")


class ConvergenceFixture(unittest.TestCase):
    def setUp(self) -> None:
        self.temp = tempfile.TemporaryDirectory(prefix="th-update-converge-")
        # Windows runners may expose TEMP through an 8.3 alias (RUNNER~1).
        # Supply the canonical snapshot path required by the real updater.
        self.base = Path(self.temp.name).resolve()
        self.codex_home = self.base / "codex"
        self.plugin = self.codex_home / "plugins/cache/team-harness/team-harness" / PLUGIN_VERSION
        (self.plugin / ".codex-plugin").mkdir(parents=True)
        shutil.copy2(PLUGIN / ".codex-plugin/plugin.json", self.plugin / ".codex-plugin/plugin.json")
        shutil.copytree(PLUGIN / "skills/setup", self.plugin / "skills/setup")
        shutil.copytree(PLUGIN / "skills/update/scripts", self.plugin / "skills/update/scripts")
        self.project = self.base / "project"
        self.project.mkdir()
        self.old_cwd = Path.cwd()
        self.old_codex_home = os.environ.get("CODEX_HOME")
        os.environ["CODEX_HOME"] = str(self.codex_home)
        os.chdir(self.project)

    def tearDown(self) -> None:
        os.chdir(self.old_cwd)
        if self.old_codex_home is None:
            os.environ.pop("CODEX_HOME", None)
        else:
            os.environ["CODEX_HOME"] = self.old_codex_home
        self.temp.cleanup()

    def args(self, *, runtime_approval: str | None = None, escalation_domain: str | None = None) -> argparse.Namespace:
        return argparse.Namespace(
            old_plugin=str(self.plugin),
            old_version=PLUGIN_VERSION,
            new_plugin=str(self.plugin),
            new_version=PLUGIN_VERSION,
            codex_bin=CODEX_BIN,
            runtime_approval=runtime_approval,
            escalation_domain=escalation_domain,
            expected_mcp=[],
        )

    def converge(self, native: FakeCodex, *, authorize_runtime: bool = False) -> dict[str, object]:
        # The parameter remains for old callers, but runtime approval is now a
        # retired no-op and can never authorize a policy mutation.
        approval = "legacy-approval" if authorize_runtime else None
        receipt = CONVERGE.run_convergence(self.args(runtime_approval=approval), native_runner=native)
        return CONVERGE.validate_receipt(receipt)

    def test_fresh_update_leaves_native_features_models_and_roles_to_codex(self) -> None:
        native = FakeCodex()
        first = self.converge(native)
        self.assertEqual(first["status"], "converged")
        self.assertEqual(first["changedDomains"], ["config"])
        self.assertFalse((self.codex_home / "config.toml").exists())
        self.assertFalse((self.codex_home / "agents").exists())
        settings = json.loads((self.codex_home / ".team-harness.json").read_text(encoding="utf-8"))
        self.assertNotIn("agent-scope", settings)

        current = self.converge(native, authorize_runtime=True)
        self.assertEqual(current["status"], "current")
        self.assertEqual(current["changedDomains"], [])
        self.assertFalse(current["restartRequired"])
        self.assertEqual(native.calls, [(CODEX_BIN, "mcp", "list", "--json")] * 2)

    def test_native_execution_preferences_are_preserved_without_policy_classification(self) -> None:
        config = self.codex_home / "config.toml"
        config.parent.mkdir(parents=True, exist_ok=True)
        config.write_text(
            'sandbox_mode = "read-only"\n'
            'approval_policy = "never"\n'
            'approvals_reviewer = "manual"\n'
            'custom_key = "preserve-me"\n'
            '\n'
            '[sandbox_workspace_write]\n'
            'network_access = false\n'
            'writable_roots = ["C:/operator/root"]\n',
            encoding="utf-8",
        )
        before = config.read_bytes()
        receipt = self.converge(FakeCodex(), authorize_runtime=True)
        self.assertIn(receipt["status"], {"converged", "current"})
        after = config.read_text(encoding="utf-8")
        parsed = tomllib.loads(after)
        self.assertEqual(parsed["sandbox_mode"], "read-only")
        self.assertEqual(parsed["approval_policy"], "never")
        self.assertEqual(parsed["approvals_reviewer"], "manual")
        self.assertEqual(parsed["custom_key"], "preserve-me")
        self.assertFalse(parsed["sandbox_workspace_write"]["network_access"])
        self.assertEqual(parsed["sandbox_workspace_write"]["writable_roots"], ["C:/operator/root"])
        self.assertEqual(config.read_bytes(), before)

    def test_absent_native_policy_stays_absent_with_obsidian_workspace(self) -> None:
        vault = self.base / "vault"
        vault.mkdir()
        preferences = {"logs-mode": "obsidian", "logs-path": str(vault), "logs-subfolder": "TH-notes"}
        settings = self.codex_home / ".team-harness.json"
        settings.write_text(json.dumps(preferences), encoding="utf-8")

        for scope in ("global", "project"):
            with self.subTest(scope=scope):
                current = json.loads(settings.read_text(encoding="utf-8"))
                current["agent-scope"] = scope
                settings.write_text(json.dumps(current), encoding="utf-8")
                receipt = self.converge(FakeCodex())
                self.assertIsNone(receipt["failedDomain"])
                self.assertFalse((self.codex_home / "config.toml").exists())
                self.assertFalse((self.project / ".codex").exists())
                persisted = json.loads(settings.read_text(encoding="utf-8"))
                for key, value in preferences.items():
                    self.assertEqual(persisted[key], value)
                self.assertFalse((vault / "TH-notes").exists())
                self.assertFalse((self.codex_home / "tmp").exists())

    def test_missing_windows_symlink_privilege_preserves_bridge_and_checks_all_domains(self) -> None:
        self.converge(FakeCodex(), authorize_runtime=True)
        args = self.args()
        args.old_plugin = str(self.plugin.with_name("0.0.0"))
        args.old_version = "0.0.0"
        denied = OSError(errno.EINVAL, "controlled symlink privilege failure")
        denied.winerror = 1314
        native = FakeCodex()
        with mock.patch.object(Path, "symlink_to", side_effect=denied):
            receipt = CONVERGE.validate_receipt(CONVERGE.run_convergence(args, native_runner=native))
        self.assertEqual(receipt["status"], "current")
        self.assertIsNone(receipt["failedDomain"])
        self.assertEqual(receipt["domains"]["bridge"], {
            "status": "preserved",
            "bridgeStatus": "skipped-symlink-privilege",
            "restartRequired": False,
        })
        self.assertFalse(receipt["restartRequired"])
        self.assertEqual(receipt["changedDomains"], [])
        for name in CONVERGE.DOMAIN_NAMES[1:]:
            self.assertEqual(receipt["domains"][name]["status"], "current", name)
        self.assertFalse(os.path.lexists(args.old_plugin))
        self.assertEqual(list(self.plugin.parent.glob(".*.team-harness-link-*")), [])
        self.assertIn((CODEX_BIN, "mcp", "list", "--json"), native.calls)

    def test_workspace_maintenance_preserves_selection_and_reports_bounded_diagnostics(self) -> None:
        settings = self.codex_home / ".team-harness.json"
        workspace_keys = {
            "workspace-mode", "logs-mode", "logs-path", "logs-subfolder",
            "workspace-space-id", "workspace-container-page-id",
        }
        cases = [
            ({"logs-mode": "obsidian", "logs-path": str(self.base / "vault"), "logs-subfolder": "TH"}, []),
            ({"workspace-mode": "gpt-space", "workspace-space-id": "space_one", "workspace-container-page-id": "page_one"}, []),
            ({"workspace-mode": "gpt-space", "workspace-space-id": "space_one"}, ["incomplete_space_destination"]),
            ({"workspace-mode": "local", "logs-mode": "obsidian"}, ["selector_conflict"]),
            ({"workspace-mode": None, "logs-mode": "local"}, ["invalid_workspace_mode", "selector_conflict"]),
        ]
        for preference, diagnostics in cases:
            with self.subTest(preference=preference):
                settings.write_text(json.dumps({**preference, "opaque": {"keep": [1, 2]}}), encoding="utf-8")
                native = FakeCodex()
                first = self.converge(native)
                self.assertIsNone(first["failedDomain"])
                self.assertEqual(first["domains"]["config"]["workspaceDiagnostics"], diagnostics)
                persisted = json.loads(settings.read_text(encoding="utf-8"))
                self.assertEqual({key: value for key, value in persisted.items() if key in workspace_keys}, preference)
                self.assertEqual(persisted["opaque"], {"keep": [1, 2]})
                before = settings.read_bytes()
                native.calls.clear()
                second = self.converge(native)
                self.assertEqual(second["status"], "current")
                self.assertEqual(second["domains"]["config"]["workspaceDiagnostics"], diagnostics)
                self.assertEqual(settings.read_bytes(), before)
                self.assertEqual(native.calls, [(CODEX_BIN, "mcp", "list", "--json")])

    def test_receipt_rejects_unbounded_workspace_diagnostics(self) -> None:
        receipt = self.converge(FakeCodex())
        for diagnostics in (["operator-supplied-value"], ["selector_conflict", "selector_conflict"], "selector_conflict"):
            with self.subTest(diagnostics=diagnostics):
                changed = json.loads(json.dumps(receipt))
                changed["domains"]["config"]["workspaceDiagnostics"] = diagnostics
                with self.assertRaisesRegex(CONVERGE.ConvergenceError, "RECEIPT_SCHEMA_INVALID"):
                    CONVERGE.validate_receipt(changed)

    def test_existing_alias_path_is_preserved_without_claiming_restart(self) -> None:
        self.converge(FakeCodex(), authorize_runtime=True)
        args = self.args()
        old_plugin = self.plugin.with_name("0.0.0")
        old_plugin.write_text("operator-owned alias placeholder", encoding="utf-8")
        args.old_plugin = str(old_plugin)
        args.old_version = "0.0.0"

        receipt = CONVERGE.validate_receipt(
            CONVERGE.run_convergence(args, native_runner=FakeCodex())
        )

        self.assertEqual(receipt["status"], "current")
        self.assertFalse(receipt["restartRequired"])
        self.assertEqual(receipt["domains"]["bridge"], {
            "status": "preserved",
            "bridgeStatus": "skipped-existing-path",
            "restartRequired": False,
        })
        self.assertEqual(
            old_plugin.read_text(encoding="utf-8"),
            "operator-owned alias placeholder",
        )

    def test_unmanaged_alias_is_reported_without_claiming_restart(self) -> None:
        helpers = CONVERGE.load_helpers(self.plugin)
        old_plugin = self.plugin.with_name("0.0.0")
        old_plugin.mkdir()
        external_target = self.base / "operator-owned-plugin"

        with (
            mock.patch.object(Path, "is_symlink", return_value=True),
            mock.patch.object(helpers["bridge"], "link_target", return_value=external_target),
        ):
            result = helpers["bridge"].bridge_result(old_plugin, self.plugin)

        self.assertEqual(result["status"], "skipped-unmanaged-symlink")
        self.assertFalse(result["restartRequired"])
        self.assertTrue(old_plugin.is_dir())

    def test_bridge_permission_and_unknown_errors_still_fail_closed(self) -> None:
        args = self.args()
        args.old_plugin = str(self.plugin.with_name("0.0.0"))
        args.old_version = "0.0.0"
        for error, code, retry in (
            (PermissionError(errno.EACCES, "protected cache"), "WRITE_PROTECTED", True),
            (OSError(errno.EIO, "unknown filesystem failure"), "DOMAIN_FAILED", False),
        ):
            with self.subTest(code=code), mock.patch.object(Path, "symlink_to", side_effect=error):
                receipt = CONVERGE.validate_receipt(CONVERGE.run_convergence(args, native_runner=FakeCodex()))
                self.assertEqual(receipt["status"], "partial-convergence")
                self.assertEqual(receipt["failedDomain"], "bridge")
                self.assertEqual(receipt["domains"]["bridge"]["errorCode"], code)
                self.assertEqual(receipt["domains"]["bridge"]["retryWithEscalation"], retry)
                self.assertEqual(receipt["domains"]["config"]["status"], "not-run")

    def test_config_retry_preserves_optional_bridge_without_writing_outside_scope(self) -> None:
        self.converge(FakeCodex(), authorize_runtime=True)
        settings = self.codex_home / ".team-harness.json"
        settings.write_text("{}", encoding="utf-8")
        args = self.args(escalation_domain="config")
        args.old_plugin = str(self.plugin.with_name("0.0.0"))
        args.old_version = "0.0.0"
        with mock.patch.object(Path, "symlink_to", side_effect=AssertionError("bridge must remain read-only")):
            receipt = CONVERGE.validate_receipt(CONVERGE.run_convergence(args, native_runner=FakeCodex()))
        self.assertEqual(receipt["status"], "converged")
        self.assertEqual(receipt["changedDomains"], ["config"])
        self.assertEqual(receipt["domains"]["bridge"]["bridgeStatus"], "skipped-read-only")
        self.assertFalse(receipt["restartRequired"])
        self.assertNotIn("hooks", receipt["domains"])
        self.assertFalse(os.path.lexists(args.old_plugin))

    def test_native_missing_old_snapshot_bridge_reports_optional_alias_omission(self) -> None:
        self.converge(FakeCodex(), authorize_runtime=True)
        args = self.args()
        args.old_plugin = str(self.plugin.with_name("0.0.0"))
        args.old_version = "0.0.0"
        receipt = CONVERGE.validate_receipt(CONVERGE.run_convergence(args, native_runner=FakeCodex()))
        self.assertIsNone(receipt["failedDomain"])
        bridge = receipt["domains"]["bridge"]
        if bridge["bridgeStatus"] == "skipped-symlink-privilege":
            self.assertEqual(os.name, "nt")
            self.assertFalse(receipt["restartRequired"])
            self.assertFalse(os.path.lexists(args.old_plugin))
        else:
            self.assertEqual(bridge["bridgeStatus"], "linked")
            self.assertEqual(Path(args.old_plugin).resolve(), self.plugin.resolve())
        self.assertNotIn("hooks", receipt["domains"])

    def test_partial_failure_preserves_completed_settings_and_rerun_resumes(self) -> None:
        partial = self.converge(FakeCodex(mcp={"malformed": True}))
        self.assertEqual(partial["status"], "partial-convergence")
        self.assertEqual(partial["failedDomain"], "mcp")
        self.assertEqual(partial["domains"]["mcp"]["errorCode"], "MCP_LIST_INVALID")
        self.assertEqual(partial["changedDomains"], ["config"])

        settings = (self.codex_home / ".team-harness.json").read_bytes()
        resumed = self.converge(FakeCodex())
        self.assertEqual(resumed["status"], "current")
        self.assertEqual((self.codex_home / ".team-harness.json").read_bytes(), settings)

    def test_symlinked_helper_is_rejected(self) -> None:
        helper = self.plugin / "skills/setup/scripts/manage_config.py"
        target = self.base / "unsafe-helper.py"
        target.write_text("{}", encoding="utf-8")
        helper.unlink()
        try:
            helper.symlink_to(target)
        except OSError as error:
            if getattr(error, "winerror", None) == 1314:
                self.skipTest("symlink privilege unavailable")
            raise
        unsafe = self.converge(FakeCodex())
        self.assertEqual(unsafe["failedDomain"], "preflight")
        self.assertEqual(unsafe["domains"]["bridge"]["errorCode"], "SNAPSHOT_COMPONENT_SYMLINK")

    def test_protected_config_target_requests_exact_retry_escalation(self) -> None:
        load_helpers = CONVERGE.load_helpers

        def helpers_with_protected_config(plugin: Path):
            helpers = load_helpers(plugin)

            def deny_write(*_args, **_kwargs):
                raise PermissionError(errno.EACCES, "controlled write failure")

            helpers["config"].write_atomic = deny_write
            return helpers

        with mock.patch.object(CONVERGE, "load_helpers", side_effect=helpers_with_protected_config):
            receipt = self.converge(FakeCodex())
        self.assertEqual(receipt["failedDomain"], "config")
        self.assertEqual(receipt["domains"]["config"]["errorCode"], "WRITE_PROTECTED")
        self.assertTrue(receipt["domains"]["config"]["retryWithEscalation"])

    def test_operator_owned_opaque_values_are_preserved_and_redacted(self) -> None:
        secret = "github_pat_this-must-never-appear"
        settings = self.codex_home / ".team-harness.json"
        settings.write_text(json.dumps({"opaque": {"token": secret}}), encoding="utf-8")
        receipt = self.converge(FakeCodex())
        self.assertNotIn(secret, json.dumps(receipt))
        persisted = json.loads(settings.read_text(encoding="utf-8"))
        self.assertEqual(persisted["opaque"]["token"], secret)

    def test_receipt_validator_rejects_open_or_incomplete_shapes(self) -> None:
        receipt = self.converge(FakeCodex())
        incomplete = dict(receipt)
        incomplete.pop("domains")
        with self.assertRaisesRegex(CONVERGE.ConvergenceError, "RECEIPT_SCHEMA_INVALID"):
            CONVERGE.validate_receipt(incomplete)
        open_shape = dict(receipt)
        open_shape["unexpected"] = True
        with self.assertRaisesRegex(CONVERGE.ConvergenceError, "RECEIPT_SCHEMA_INVALID"):
            CONVERGE.validate_receipt(open_shape)
        nested_open = json.loads(json.dumps(receipt))
        nested_open["domains"]["mcp"]["unexpected"] = True
        with self.assertRaisesRegex(CONVERGE.ConvergenceError, "RECEIPT_SCHEMA_INVALID"):
            CONVERGE.validate_receipt(nested_open)

    def test_snapshot_components_and_helper_identity_reject_tampering(self) -> None:
        scripts = self.plugin / "skills/setup/scripts"
        real_scripts = self.plugin / "skills/setup/scripts-real"
        scripts.rename(real_scripts)
        try:
            scripts.symlink_to(real_scripts, target_is_directory=True)
        except OSError as error:
            if getattr(error, "winerror", None) == 1314:
                self.skipTest("symlink privilege unavailable")
            raise
        linked = self.converge(FakeCodex())
        self.assertEqual(linked["failedDomain"], "preflight")
        self.assertEqual(linked["domains"]["bridge"]["errorCode"], "SNAPSHOT_COMPONENT_SYMLINK")

        scripts.unlink()
        real_scripts.rename(scripts)
        helper = scripts / "manage_config.py"
        helper.write_text(helper.read_text(encoding="utf-8") + "\n", encoding="utf-8")
        tampered = self.converge(FakeCodex())
        self.assertEqual(tampered["failedDomain"], "preflight")
        self.assertEqual(tampered["domains"]["bridge"]["errorCode"], "HELPER_IDENTITY_MISMATCH")

    def test_update_without_retired_hooks_is_idempotent(self) -> None:
        self.assertFalse((self.plugin / "hooks").exists())
        first = self.converge(FakeCodex(), authorize_runtime=True)
        self.assertIsNone(first["failedDomain"])
        config = self.codex_home / "config.toml"
        second = self.converge(FakeCodex())
        self.assertEqual(second["status"], "current")
        self.assertNotIn("hooks", second["domains"])
        self.assertFalse(second["restartRequired"])
        self.assertFalse(config.exists())
        self.assertFalse((self.plugin / "hooks").exists())

    def test_legacy_runtime_approval_is_ignored_and_never_writes_policy(self) -> None:
        config = self.codex_home / "config.toml"
        config.parent.mkdir(parents=True, exist_ok=True)
        config.write_text(
            'sandbox_mode = "read-only"\n'
            'approval_policy = "never"\n'
            'approvals_reviewer = "manual"\n'
            '\n'
            '[sandbox_workspace_write]\n'
            'network_access = false\n'
            'writable_roots = ["C:/operator/root"]\n',
            encoding="utf-8",
        )
        receipt = CONVERGE.validate_receipt(CONVERGE.run_convergence(
            self.args(runtime_approval="0" * 64),
            native_runner=FakeCodex(),
        ))
        self.assertIn(receipt["status"], {"converged", "current"})
        self.assertIsNone(receipt["pendingDecision"])
        self.assertNotIn("runtime", receipt["domains"])
        parsed = tomllib.loads(config.read_text(encoding="utf-8"))
        self.assertEqual(parsed["sandbox_mode"], "read-only")
        self.assertEqual(parsed["approval_policy"], "never")
        self.assertEqual(parsed["approvals_reviewer"], "manual")
        self.assertFalse(parsed["sandbox_workspace_write"]["network_access"])
        self.assertEqual(parsed["sandbox_workspace_write"]["writable_roots"], ["C:/operator/root"])

    def test_native_output_limit_is_enforced_while_streaming(self) -> None:
        with self.assertRaisesRegex(CONVERGE.ConvergenceError, "NATIVE_COMMAND_OUTPUT_TOO_LARGE"):
            CONVERGE.run_native([
                sys.executable,
                "-c",
                f"import sys; sys.stdout.write('x' * {CONVERGE.MAX_NATIVE_OUTPUT + 1})",
            ])

    def test_native_process_group_options_are_platform_specific(self) -> None:
        self.assertEqual(
            CONVERGE.process_group_options("nt"),
            {"creationflags": CONVERGE.WINDOWS_CREATE_NEW_PROCESS_GROUP},
        )
        self.assertEqual(CONVERGE.process_group_options("posix"), {"start_new_session": True})

    def test_escalated_retry_cannot_write_a_second_domain(self) -> None:
        path = self.codex_home / ".team-harness.json"
        original = b"{}"
        path.write_bytes(original)
        native = FakeCodex()
        receipt = CONVERGE.validate_receipt(CONVERGE.run_convergence(
            self.args(escalation_domain="bridge"), native_runner=native,
        ))
        self.assertEqual(receipt["failedDomain"], "config")
        self.assertEqual(receipt["domains"]["config"]["errorCode"], "ESCALATION_SCOPE_EXCEEDED")
        self.assertEqual(path.read_bytes(), original)
        self.assertEqual(native.calls, [])

    def test_mcp_parser_rejects_unknown_native_fields(self) -> None:
        native = FakeCodex(mcp=[{
            "name": "docs",
            "enabled": True,
            "transport": {"type": "stdio", "command": "server", "args": []},
            "unexpected": "opaque",
        }])
        receipt = self.converge(native, authorize_runtime=True)
        self.assertEqual(receipt["failedDomain"], "mcp")
        self.assertEqual(receipt["domains"]["mcp"]["errorCode"], "MCP_LIST_INVALID")

    def test_legacy_and_custom_native_toml_stays_byte_exact(self) -> None:
        path = self.codex_home / "config.toml"
        for config in (
            b'[agents]\ndefault_subagent_model = "gpt-6.2-sol"\ndefault_subagent_reasoning_effort = "max"\n',
            b'model = "selected"\n[agents]\ndefault_subagent_reasoning_effort = "high"\n',
            b'model = "selected"\n[features]\nmulti_agent = false\nmulti_agent_v2 = false\n',
        ):
            with self.subTest(config=config):
                path.write_bytes(config)
                receipt = self.converge(FakeCodex())
                self.assertIsNone(receipt["failedDomain"])
                self.assertEqual(path.read_bytes(), config)
                self.assertFalse(path.with_name("config.toml.bak").exists())

    def test_helper_integrity_is_verified_before_import(self) -> None:
        helper = self.plugin / "skills/setup/scripts/retire_agents.py"
        helper.write_text(helper.read_text(encoding="utf-8") + "\n", encoding="utf-8")
        receipt = self.converge(FakeCodex())
        self.assertEqual(receipt["failedDomain"], "preflight")
        self.assertEqual(receipt["domains"]["bridge"]["errorCode"], "HELPER_IDENTITY_MISMATCH")

    def test_relative_codex_binary_is_rejected_before_execution(self) -> None:
        args = self.args()
        args.codex_bin = "true"
        receipt = CONVERGE.validate_receipt(CONVERGE.run_convergence(args, native_runner=FakeCodex()))
        self.assertEqual(receipt["failedDomain"], "preflight")
        self.assertEqual(receipt["domains"]["bridge"]["errorCode"], "CODEX_BINARY_INVALID")

    def test_receipt_has_no_runtime_approval_fingerprint(self) -> None:
        receipt = self.converge(FakeCodex())
        self.assertIsNone(receipt["pendingDecision"])
        self.assertNotIn("approvalFingerprint", json.dumps(receipt))
        self.assertNotIn("runtime", receipt["domains"])

    def test_native_timeout_survives_early_pipe_close(self) -> None:
        previous = CONVERGE.NATIVE_TIMEOUT_SECONDS
        CONVERGE.NATIVE_TIMEOUT_SECONDS = 0.1
        try:
            with self.assertRaisesRegex(CONVERGE.ConvergenceError, "NATIVE_COMMAND_TIMEOUT"):
                CONVERGE.run_native([
                    sys.executable,
                    "-c",
                    "import os,time; os.close(1); os.close(2); time.sleep(2)",
                ])
        finally:
            CONVERGE.NATIVE_TIMEOUT_SECONDS = previous

    def test_convergence_retires_exact_legacy_files_and_keeps_custom_ones(self) -> None:
        agents = self.codex_home / "agents"
        agents.mkdir()
        managed = b'# Team Harness fixture\nname = "architect"\n'
        custom = managed + b'description = "My architecture review"\n'
        old_file = agents / "architect.toml"
        old_file.write_bytes(managed.replace(b"\n", b"\r\n"))
        modified_file = agents / "tester.toml"
        modified_file.write_bytes(custom)
        unrelated = agents / "my-tool.toml"
        unrelated.write_bytes(managed)
        project_agents = self.project / ".codex" / "agents"
        project_agents.mkdir(parents=True)
        project_file = project_agents / old_file.name
        project_file.write_bytes(managed)
        originals = {path: path.read_bytes() for path in (modified_file, unrelated, project_file)}

        load_helpers = CONVERGE.load_helpers

        def load_fixture(plugin: Path):
            helpers = load_helpers(plugin)
            digest = hashlib.sha256(managed).hexdigest()
            helpers["legacyAgents"].RELEASED_DIGESTS = {name: (digest,) for name in (old_file.name, modified_file.name)}
            return helpers

        with mock.patch.object(CONVERGE, "load_helpers", side_effect=load_fixture):
            first = self.converge(FakeCodex())
            second = self.converge(FakeCodex())

        self.assertEqual(first["domains"]["legacyAgents"]["removedCount"], 1)
        self.assertEqual(first["domains"]["legacyAgents"]["preservedCount"], 1)
        self.assertFalse(old_file.exists())
        self.assertEqual({path: path.read_bytes() for path in originals}, originals)
        self.assertEqual(second["status"], "current")
        self.assertEqual(second["domains"]["legacyAgents"]["removedCount"], 0)

    def test_existing_helper_clis_remain_compatible(self) -> None:
        env = os.environ.copy()
        scripts = self.plugin / "skills/setup/scripts"
        commands = [
            [sys.executable, str(scripts / "manage_config.py"), "ensure", "--version", PLUGIN_VERSION],
            [sys.executable, str(scripts / "retire_agents.py"), "--scope", "global"],
        ]
        for command in commands:
            result = subprocess.run(command, env=env, text=True, capture_output=True, timeout=20, check=False)
            self.assertEqual(result.returncode, 0, result.stderr)
            self.assertIsInstance(json.loads(result.stdout), dict)


if __name__ == "__main__":
    unittest.main()
