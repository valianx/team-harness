#!/usr/bin/env node

import assert from "node:assert/strict";
import { access, chmod, lstat, mkdtemp, mkdir, readFile, rm, symlink, writeFile } from "node:fs/promises";
import { tmpdir } from "node:os";
import { join, sep } from "node:path";
import { syncCodexPackageAssets } from "../tools/codex-runtime/sync-skills.mjs";

const rootDir = await mkdtemp(join(tmpdir(), "th-package-assets-"));

async function assertCheckReportsEach(relativePaths) {
  const writes = [];
  const originalWrite = process.stderr.write;
  process.stderr.write = (chunk) => {
    writes.push(String(chunk));
    return true;
  };
  try {
    await assert.rejects(syncCodexPackageAssets({ rootDir, check: true }), /assets are stale/);
  } finally {
    process.stderr.write = originalWrite;
  }
  const output = writes.join("");
  for (const relativePath of relativePaths) {
    const platformPath = relativePath.split("/").join(sep);
    assert.equal(output.includes(`plugins${sep}team-harness${sep}${platformPath}`), true,
      `check mode must report the specific stale asset: ${relativePath}`);
  }
}

try {
  for (const directory of [".claude-plugin", "references/_shared", "docs", "hooks", "runtime/schema"]) {
    await mkdir(join(rootDir, directory), { recursive: true });
  }
  await writeFile(join(rootDir, ".claude-plugin/plugin.json"), "Claude manifest fixture\n");
  await writeFile(join(rootDir, "hooks/run-ts-hook.sh"), "Claude hook fixture\n");
  await writeFile(join(rootDir, "references/retired-agent.md"), "retired agent fixture\n");
  await writeFile(join(rootDir, "references/_shared/context.md"), "shared agent context\n");
  await writeFile(join(rootDir, "docs/agent-authoring.md"), "retired doc fixture\n");
  await writeFile(join(rootDir, "runtime/schema/runtime-docs.json"), JSON.stringify({
    schema_version: 1, documents: ["agent-authoring.md"],
  }));

  await syncCodexPackageAssets({ rootDir, check: false });
  const packageRoot = join(rootDir, "plugins/team-harness");
  for (const relativePath of ["references/retired-agent.md", "references/_shared/context.md", "docs/agent-authoring.md"]) {
    assert.equal(await readFile(join(packageRoot, relativePath), "utf8"),
      await readFile(join(rootDir, relativePath), "utf8"));
  }
  for (const relativePath of [".claude-plugin", "hooks"]) {
    await assert.rejects(access(join(packageRoot, relativePath)), { code: "ENOENT" });
  }
  await syncCodexPackageAssets({ rootDir, check: true });

  await rm(join(rootDir, "references/retired-agent.md"));
  await rm(join(rootDir, "docs/agent-authoring.md"));
  const unownedDoc = join(packageRoot, "docs/operator.md");
  await writeFile(unownedDoc, "preserve operator doc file\n");
  const retiredAssets = ["references/retired-agent.md", "docs/agent-authoring.md"];
  await assertCheckReportsEach(retiredAssets);
  for (const relativePath of retiredAssets) {
    assert.equal(await access(join(packageRoot, relativePath)).then(() => true, () => false), true,
      `check mode must preserve the retired generated asset: ${relativePath}`);
  }
  await syncCodexPackageAssets({ rootDir, check: false });
  for (const relativePath of retiredAssets) {
    await assert.rejects(access(join(packageRoot, relativePath)), { code: "ENOENT" });
  }
  assert.equal(await readFile(unownedDoc, "utf8"), "preserve operator doc file\n");
  await syncCodexPackageAssets({ rootDir, check: true });

  const unownedLinkTarget = join(rootDir, "external-unowned");
  const unownedLinkSentinel = join(unownedLinkTarget, "sentinel.txt");
  const unownedLink = join(packageRoot, "docs/operator-link.md");
  await mkdir(unownedLinkTarget, { recursive: true });
  await writeFile(unownedLinkSentinel, "preserve external sentinel\n");
  await symlink(unownedLinkTarget, unownedLink, process.platform === "win32" ? "junction" : "dir");
  for (const check of [true, false]) {
    await syncCodexPackageAssets({ rootDir, check });
    assert.equal((await lstat(unownedLink)).isSymbolicLink(), true);
    assert.equal(await readFile(unownedLinkSentinel, "utf8"), "preserve external sentinel\n");
  }

  const staleAgentSource = join(rootDir, "references/retired-agent.md");
  const staleAgentTarget = join(packageRoot, "references/retired-agent.md");
  const staleAgentExternal = join(rootDir, "external-agent");
  const staleAgentSentinel = join(staleAgentExternal, "sentinel.txt");
  await writeFile(staleAgentSource, "owned stale agent\n");
  await syncCodexPackageAssets({ rootDir, check: false });
  await rm(staleAgentSource);
  await rm(staleAgentTarget);
  await mkdir(staleAgentExternal, { recursive: true });
  await writeFile(staleAgentSentinel, "preserve stale-agent target\n");
  await symlink(staleAgentExternal, staleAgentTarget, process.platform === "win32" ? "junction" : "dir");
  await assertCheckReportsEach(["references/retired-agent.md"]);
  assert.equal((await lstat(staleAgentTarget)).isSymbolicLink(), true);
  await syncCodexPackageAssets({ rootDir, check: false });
  await assert.rejects(lstat(staleAgentTarget), { code: "ENOENT" });
  assert.equal(await readFile(staleAgentSentinel, "utf8"), "preserve stale-agent target\n");

  const sharedSource = join(rootDir, "references/_shared/context.md");
  const sharedTarget = join(packageRoot, "references/_shared/context.md");
  await writeFile(sharedSource, "changed shared agent context\n");
  await assertCheckReportsEach(["references/_shared/context.md"]);
  await syncCodexPackageAssets({ rootDir, check: false });
  assert.equal(await readFile(sharedTarget, "utf8"), "changed shared agent context\n");
  if (process.platform !== "win32") {
    await chmod(sharedSource, 0o755);
    await assertCheckReportsEach(["references/_shared/context.md"]);
    await syncCodexPackageAssets({ rootDir, check: false });
    assert.equal((await lstat(sharedTarget)).mode & 0o777, 0o755);
  }
  await syncCodexPackageAssets({ rootDir, check: true });

  const nestedUnrelated = join(rootDir, "nested-unrelated");
  const nestedTarget = join(packageRoot, "references/_shared");
  const nestedSentinel = join(nestedUnrelated, "context.md");
  await mkdir(nestedUnrelated);
  await writeFile(nestedSentinel, "preserve nested sentinel\n");
  await rm(nestedTarget, { recursive: true });
  await symlink(nestedUnrelated, nestedTarget, process.platform === "win32" ? "junction" : "dir");
  for (const check of [true, false]) {
    await assert.rejects(syncCodexPackageAssets({ rootDir, check }), /symbolic[- ]link/);
    assert.equal(await readFile(nestedSentinel, "utf8"), "preserve nested sentinel\n");
  }
  await rm(nestedTarget);
  await syncCodexPackageAssets({ rootDir, check: false });

  const unrelated = join(rootDir, "unrelated");
  const sentinel = join(unrelated, "sentinel.txt");
  const agentTarget = join(packageRoot, "references");
  await mkdir(unrelated);
  await writeFile(sentinel, "preserve root sentinel\n");
  await rm(agentTarget, { recursive: true });
  await symlink(unrelated, agentTarget, process.platform === "win32" ? "junction" : "dir");
  for (const check of [true, false]) {
    await assert.rejects(syncCodexPackageAssets({ rootDir, check }), /symbolic-link/);
    assert.equal(await readFile(sentinel, "utf8"), "preserve root sentinel\n");
  }
} finally {
  await rm(rootDir, { recursive: true, force: true });
}

process.stdout.write("Codex package assets: PASS\n");
