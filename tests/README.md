# Team Harness tests

Exercise behavior a developer relies on, including skill discovery and resources,
installation and update, workspace continuity, hooks and deterministic helpers.
Review guidance in its workflow and preserve flexibility in wording and layout.

## Run

```bash
npm ci --prefix hooks/ts --no-audit --no-fund
bash tests/run-all.sh
```

Use the runtimes listed in the [CI workflow](../.github/workflows/test.yml).
The aggregate uses Git, Bash, Python, Node, npm, uv and Go.
`TH_REQUIRE_RUNTIMES=1` makes missing prerequisites fail where the runner
declares them required. Read the reported omissions.

For focused checks, use the command in the runner or the
[testing guide](../docs/testing.md). These entry points cover installation
and portable package behavior.

```bash
go test . ./cmd/install/ -count=1
node tests/test_direct_development.mjs
node tests/test_pi_settings.mjs
python3 tests/test_security_scan.py
```

Use `bash tests/run-behavioral.sh` for the additional process and terminal
scenarios. Native Pi package verification provisions its own fixture in CI.
Use a separate, scoped evaluation for model quality or usage comparisons.
