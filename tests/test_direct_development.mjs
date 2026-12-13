import assert from "node:assert/strict";
import { lstat, readFile, readdir } from "node:fs/promises";
import { join } from "node:path";
import { fileURLToPath } from "node:url";

const root = fileURLToPath(new URL("../", import.meta.url));
const packages = [
  "skills",
  "plugins/team-harness/skills",
  "installer-assets/pi-skills",
  "installer-assets/opencode-skills",
];
const template = "spec/assets/plan.md";
const plan = await readFile(join(root, "skills", template));
const aliases = JSON.parse(await readFile(join(root, "installer-assets/opencode-resources.json"), "utf8"));
for (const directory of packages) {
  const skills = join(root, directory);
  for (const name of ["pipeline", "pipelines"]) {
    await assert.rejects(lstat(join(skills, name, "SKILL.md")), { code: "ENOENT" }, directory);
  }
  for (const name of ["spec", "implement", "validate", "verify", "review-pr", "create-pr", "workspace"]) {
    const entry = await readFile(join(skills, name, "SKILL.md"), "utf8");
    assert.doesNotMatch(entry, /(?:\.\.\/|\/th:|team-harness:)pipelines?(?:\/|\s|`)/, directory);
  }
  if (directory === "installer-assets/opencode-skills") {
    assert.equal(aliases[template], "skills/" + template);
  } else {
    assert.deepEqual(await readFile(join(skills, template)), plan, directory);
  }
}
for (const dir of [".codex/agents", "plugins/team-harness/skills/setup/assets/agents"]) {
  const names = await readdir(join(root, dir));
  assert.ok(names.includes("inline-reviewer.toml"), dir);
  assert.deepEqual(names.filter(name => name.startsWith("pipeline-")), [], dir);
}
console.log("Direct development entry points and Markdown plan assets passed");
