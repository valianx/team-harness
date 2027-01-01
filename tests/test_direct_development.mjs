import assert from "node:assert/strict";
import { lstat, readFile, readdir } from "node:fs/promises";
import { join } from "node:path";
import { fileURLToPath } from "node:url";

const root = fileURLToPath(new URL("../", import.meta.url));
for (const [path, control] of [
  ["skills/analyze/SKILL.md", /^disable-model-invocation: true$/m],
  ["installer-assets/pi-skills/analyze/SKILL.md", /^disable-model-invocation: true$/m],
  ["installer-assets/opencode-skills/analyze/SKILL.md", /^  opencode\/autoinvoke: "false"$/m],
  ["plugins/team-harness/skills/analyze/agents/openai.yaml", /^policy:\r?\n  allow_implicit_invocation: false$/m],
]) {
  assert.match(await readFile(join(root, path), "utf8"), control, path);
}
const packages = [
  "skills",
  "plugins/team-harness/skills",
  "installer-assets/pi-skills",
  "installer-assets/opencode-skills",
];
const resources = [
  "review-pr/references/checks.md",
  "review-pr/references/publication.md",
  "review-pr/references/regression-probes.md",
  "review-pr/references/external-evidence.md",
  "plan/assets/plan.md",
  "plan/references/author-review.md",
  "plan/references/dependency-maintenance.md",
  "plan/references/development-phases.md",
  "plan/references/quality-runner.md",
  "plan/references/upstream-tools.md",
  "tmux/scripts/herdr-message.mjs",
  "validate/scripts/bounded-command.mjs",
  "validate/scripts/cli-entrypoint.mjs",
  "validate/scripts/code-hygiene.mjs",
  "validate/scripts/quality-lib.mjs",
  "validate/scripts/quality-runner.mjs",
  "validate/scripts/test-transition.mjs",
  "verify/scripts/review-surface.mjs",
  "workspace/scripts/workspace-identity.mjs",
];
const aliases = JSON.parse(await readFile(join(root, "installer-assets/opencode-resources.json"), "utf8"));
for (const directory of packages) {
  const skills = join(root, directory);
  for (const name of ["pipeline", "pipelines", "spec"]) {
    await assert.rejects(lstat(join(skills, name, "SKILL.md")), { code: "ENOENT" }, directory);
  }
  for (const name of ["analyze", "plan", "implement", "validate", "verify", "review-pr", "create-pr", "workspace"]) {
    const entry = await readFile(join(skills, name, "SKILL.md"), "utf8");
    assert.doesNotMatch(entry, /(?:\.\.\/|\/th:|team-harness:)(?:pipelines?|spec)(?:\/|\s|`)/, directory);
  }
  for (const key of resources) {
    const source = "skills/" + key;
    if (directory === "installer-assets/opencode-skills") {
      assert.equal(aliases[key], source);
      await assert.rejects(lstat(join(skills, key)), { code: "ENOENT" });
    } else if (directory !== "skills") {
      assert.deepEqual(await readFile(join(skills, key)), await readFile(join(root, source)), key);
    }
  }
}
for (const dir of ["agents", ".codex/agents", "plugins/team-harness/agents", "plugins/team-harness/skills/setup/assets/agents"]) {
  const entries = await readdir(join(root, dir)).catch(error => {
    if (error.code !== "ENOENT") throw error;
    return [];
  });
  assert.deepEqual(entries.filter(name => /\.(toml|md)$/.test(name)), [], dir);
}
await assert.rejects(lstat(join(root, "references/ref-intake-flows.md")), { code: "ENOENT" });
console.log("Direct development entry points and Markdown plan assets passed");
