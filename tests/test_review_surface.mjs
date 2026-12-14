#!/usr/bin/env node

import assert from "node:assert/strict";
import { execFile } from "node:child_process";
import { mkdtemp, mkdir, readFile, rm, writeFile } from "node:fs/promises";
import { tmpdir } from "node:os";
import path from "node:path";
import { promisify } from "node:util";
import { fileURLToPath, pathToFileURL } from "node:url";

import { CHECKERS, canonicalSourceFor, computeReviewSurface, mirrorFor, provenMirrors } from "../skills/verify/scripts/review-surface.mjs";

const run = promisify(execFile);
const failures = [];
const REPO_ROOT = fileURLToPath(new URL("..", import.meta.url));

async function git(root, args) {
  await run("git", ["-C", root, ...args], { windowsHide: true });
}

async function write(root, relative, body) {
  const target = path.join(root, relative);
  await mkdir(path.dirname(target), { recursive: true });
  await writeFile(target, body);
}

async function withRepository(callback) {
  const root = await mkdtemp(path.join(tmpdir(), "th-review-surface-"));
  try {
    await git(root, ["init", "-q", "-b", "main"]);
    await git(root, ["config", "user.email", "test@example.invalid"]);
    await git(root, ["config", "user.name", "Test"]);
    await write(root, "README.md", "base\n");
    await git(root, ["add", "-A"]);
    await git(root, ["commit", "-q", "-m", "base"]);
    await callback(root);
  } finally {
    await rm(root, { recursive: true, force: true });
  }
}

async function check(name, callback) {
  try { await callback(); process.stdout.write(`  [PASS] ${name}\n`); }
  catch (error) { failures.push(name); process.stdout.write(`  [FAIL] ${name}: ${error.message}\n`); }
}

console.log("=== Review surface ===");

await check("counts only edited lines when a verified mirror moves", async () => withRepository(async root => {
  const script = "skills/verify/scripts/review-surface.mjs";
  for (const file of [script, "skills/validate/scripts/cli-entrypoint.mjs"]) {
    await write(root, file, await readFile(path.join(REPO_ROOT, file)));
  }
  await write(root, "tools/codex-runtime/sync-skills.mjs", "process.exitCode = 0;");
  const body = "unchanged example line\n".repeat(20);
  await write(root, "old.md", body + "before\n");
  await write(root, "references/guía.md", body + "after\n");
  await git(root, ["add", "-A"]);
  await git(root, ["commit", "-qm", "before move"]);
  await rm(path.join(root, "old.md"));
  const mirror = "plugins/team-harness/references/guía.md";
  await write(root, mirror, body + "after\n");
  await git(root, ["add", "-A"]);
  await git(root, ["commit", "-qm", "move and edit"]);
  const helper = await import(pathToFileURL(path.join(root, script)));
  const result = await helper.computeReviewSurface({ repoRoot: root, range: "HEAD^...HEAD" });
  assert.equal(result.excluded_line_count, 2);
  assert.equal(result.excluded[0].path, mirror);
  assert.equal(result.fully_verified, true);
}));

await check("suggests focused checks from committed evidence without running project code", async () => withRepository(async root => {
  await write(root, "package.json", '{"scripts":{"test":"exit 1"}}');
  await write(root, ".github/workflows/build.yml", "name: build\n");
  await write(root, "src/session.ts", "const token = 'fixture-private-value';\n");
  await write(root, "asset.bin", Buffer.from([0, 1, 2]));
  await git(root, ["add", "-A"]);
  await git(root, ["commit", "-qm", "change"]);
  await write(root, "README.md", "local edits\n");
  const result = await computeReviewSurface({ repoRoot: root, range: "HEAD^...HEAD" });
  assert.equal(result.changed_path_count, 4);
  assert.deepEqual(result.suggested_checks, ["dependencies", "project-tests", "secrets", "security", "static-analysis", "workflows"]);
  assert.deepEqual(result.risk_signals.unscannable_paths, ["asset.bin"]);
  assert.doesNotMatch(JSON.stringify(result), /fixture-private-value/);
}));

await check("uses the old path for routing when a workflow moves out of scope", async () => withRepository(async root => {
  await write(root, ".github/workflows/ci.yml", "name: ci\n");
  await git(root, ["add", "-A"]);
  await git(root, ["commit", "-qm", "workflow"]);
  await git(root, ["mv", ".github/workflows/ci.yml", "old.yml"]);
  await git(root, ["commit", "-qm", "move"]);
  const result = await computeReviewSurface({ repoRoot: root, range: "HEAD^..HEAD" });
  assert.ok(result.suggested_checks.includes("workflows"));
}));

await check("maps every projection family to its canonical source", () => {
  const cases = [
    ["plugins/team-harness/references/qa.md", "references/qa.md"],
    ["plugins/team-harness/references/_shared/ac-evidence.md", "references/_shared/ac-evidence.md"],
    ["plugins/team-harness/hooks/run-ts-hook.sh", "hooks/run-ts-hook.sh"],
    ["plugins/team-harness/docs/conventions.md", "docs/conventions.md"],
    ["plugins/team-harness/.claude-plugin/plugin.json", ".claude-plugin/plugin.json"],
    ["plugins/team-harness/skills/validate/scripts/quality-runner.mjs", "skills/validate/scripts/quality-runner.mjs"],
    ["installer-assets/opencode-skills/verify/scripts/review-fan.mjs", "skills/verify/scripts/review-fan.mjs"],
  ];
  for (const [projection, expected] of cases) assert.equal(canonicalSourceFor(projection), expected);
});

await check("maps a derived artifact to no source, so it stays in review", () => {
  for (const derived of [
    "plugins/team-harness/skills/verify/SKILL.md",
    "plugins/team-harness/skills/verify/canonical.md",
    ".codex/references/qa.toml",
    "runtime/codex/instructions/qa.md",
    "references/qa.md",
    "docs/observability.md",
  ]) {
    assert.equal(canonicalSourceFor(derived), null, derived);
  }
});

await check("withholds every exclusion when a covering checker cannot run", async () => withRepository(async (root) => {
  await write(root, "references/a.md", "canonical\n");
  await write(root, "plugins/team-harness/references/a.md", "canonical\n");
  await git(root, ["add", "-A"]);
  await git(root, ["commit", "-q", "-m", "mirror"]);
  const result = await computeReviewSurface({ repoRoot: root, range: "HEAD~1..HEAD" });
  assert.equal(result.verdict, "pass");
  assert.deepEqual(result.excluded, []);
  assert.deepEqual(result.pathspec, []);
  assert.equal(result.fully_verified, false);
  assert.ok(result.withheld_by.length > 0, "no withholding checker was named");
}));

await check("names the checker that withheld eligibility", async () => withRepository(async (root) => {
  await write(root, "references/a.md", "x\n");
  await git(root, ["add", "-A"]);
  await git(root, ["commit", "-q", "-m", "change"]);
  const result = await computeReviewSurface({ repoRoot: root, range: "HEAD~1..HEAD" });
  const names = CHECKERS.map((entry) => entry.name);
  for (const entry of result.withheld_by) {
    assert.ok(names.some((name) => entry.startsWith(`${name}:`)), `unknown withholding entry ${entry}`);
  }
}));

await check("refuses a range that does not resolve", async () => withRepository(async (root) => {
  const result = await computeReviewSurface({ repoRoot: root, range: "nosuchref..HEAD" });
  assert.equal(result.verdict, "fail");
  assert.equal(result.error_code, "RANGE_NOT_COMMITTED");
}));

await check("refuses a missing range argument", async () => {
  const result = await computeReviewSurface({});
  assert.equal(result.error_code, "ARGUMENT_INVALID");
});

await check("excludes only byte-identical mirrors on the real repository", async () => {
  const result = await computeReviewSurface({ repoRoot: REPO_ROOT, range: "HEAD~1..HEAD" });
  assert.equal(result.verdict, "pass");
  for (const entry of result.excluded) {
    assert.equal(canonicalSourceFor(entry.path), entry.source);
    assert.equal(entry.provenance, "byte-identical-mirror");
  }
});

await check("proves mirror equality at the reviewed head, not at whatever is checked out", async () => withRepository(async (root) => {
  // The projection is identical to its source at the first commit and drifts at the second.
  await write(root, "references/a.md", "canonical v1\n");
  await write(root, "plugins/team-harness/references/a.md", "canonical v1\n");
  await git(root, ["add", "-A"]);
  await git(root, ["commit", "-q", "-m", "identical"]);
  const identical = (await run("git", ["-C", root, "rev-parse", "HEAD"])).stdout.trim();

  await write(root, "references/a.md", "canonical v2\n");
  await write(root, "plugins/team-harness/references/a.md", "STALE MIRROR\n");
  await git(root, ["add", "-A"]);
  await git(root, ["commit", "-q", "-m", "drifted"]);
  const drifted = (await run("git", ["-C", root, "rev-parse", "HEAD"])).stdout.trim();

  // Check out the identical commit, then ask about the drifted one. Reading the working tree
  // would report the mirror as byte-identical; reading the reviewed head must not.
  await git(root, ["checkout", "-q", identical]);
  const paths = ["plugins/team-harness/references/a.md"];
  assert.deepEqual(
    (await provenMirrors(root, drifted, paths)).map((entry) => entry.path),
    [],
    "a mirror that drifted at the reviewed head was excluded from the review surface",
  );
  assert.deepEqual(
    (await provenMirrors(root, identical, paths)).map((entry) => entry.path),
    paths,
    "a mirror identical at the reviewed head was not excluded",
  );
}));

await check("emits literal exclude pathspecs so a metacharacter cannot widen the exclusion", async () => {
  const result = await computeReviewSurface({ repoRoot: REPO_ROOT, range: "HEAD~1..HEAD" });
  for (const entry of result.pathspec) {
    assert.ok(entry.startsWith(":(literal,exclude)"), `non-literal pathspec: ${entry}`);
    assert.equal(entry.slice(":(literal,exclude)".length).length > 0, true);
  }
  assert.equal(result.pathspec.length, result.excluded.length);
});

await check("attributes each exclusion to the checker that proves it", () => {
  assert.equal(mirrorFor("plugins/team-harness/hooks/ts/dist/session-start.cjs").checker, "sync-skills");
  assert.equal(mirrorFor("plugins/team-harness/references/qa.md").checker, "sync-skills");
  assert.equal(mirrorFor("runtime/codex/instructions/qa.md"), null);
});

if (failures.length > 0) {
  console.error(`${failures.length} review surface checks failed: ${failures.join(", ")}`);
  process.exitCode = 1;
}
