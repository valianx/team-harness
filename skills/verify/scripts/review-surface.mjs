#!/usr/bin/env node
/** Gather read-only evidence for a committed change. Consumer project scripts are never executed. */

import { execFile } from "node:child_process";
import { realpath } from "node:fs/promises";
import { fileURLToPath } from "node:url";
import path from "node:path";
import process from "node:process";
import { promisify } from "node:util";
import { isDirectExecution } from "../../validate/scripts/cli-entrypoint.mjs";

export const REVIEW_SURFACE_SCHEMA_VERSION = 1;

const run = promisify(execFile);

const MAX_BUFFER = 8 * 1024 * 1024;
const DIFF = ["diff", "--no-ext-diff", "--no-textconv", "--no-color", "--find-renames"];
const MAX_CRITERIA = 256;
const RANGE = /^([^\s.]+(?:\.[^\s.]+)*)(\.{2,3})([^\s.]+(?:\.[^\s.]+)*)$/;
const CHECKER_TIMEOUT_MS = 300_000;

export const ERROR_CODES = new Set([
  "ARGUMENT_INVALID",
  "REPOSITORY_UNRESOLVED",
  "RANGE_NOT_COMMITTED",
  "RANGE_MERGE_BASE_UNSUPPORTED",
  "CRITERIA_FILE_UNAVAILABLE",
  "CRITERIA_EMPTY",
  "CRITERIA_TOO_MANY",
  "INTERNAL_ERROR",
]);

/**
 * Each checker proves a class of mirrored paths. `--check` is run, never the writing mode:
 * a checker that repairs drift instead of reporting it would manufacture its own evidence.
 */
export const CHECKERS = [
  { name: "sync-skills", argv: ["tools/codex-runtime/sync-skills.mjs", "--check"] },
];

/**
 * A projection path maps to exactly one canonical source. Only byte-identical mirrors are
 * excludable: a derived artifact (an adapter, a generated TOML) is not byte-equal to any source,
 * so it stays in review even though a checker regenerates it.
 */
const MIRRORS = [
  [/^plugins\/team-harness\/(references\/.+)$/, (m) => m[1], "sync-skills"],
  [/^plugins\/team-harness\/(hooks\/.+)$/, (m) => m[1], "sync-skills"],
  [/^plugins\/team-harness\/(docs\/.+)$/, (m) => m[1], "sync-skills"],
  [/^plugins\/team-harness\/(\.claude-plugin\/.+)$/, (m) => m[1], "sync-skills"],
  [/^plugins\/team-harness\/skills\/([^/]+)\/(scripts\/.+)$/, (m) => `skills/${m[1]}/${m[2]}`, "sync-skills"],
  [/^installer-assets\/opencode-skills\/([^/]+)\/(scripts\/.+)$/, (m) => `skills/${m[1]}/${m[2]}`, "sync-skills"],
];

function fail(code) {
  throw new Error(ERROR_CODES.has(code) ? code : "INTERNAL_ERROR");
}

/** The canonical source a projection path mirrors, or null when the path is not a mirror. */
export function canonicalSourceFor(projectionPath) {
  return mirrorFor(projectionPath)?.source ?? null;
}

/** The canonical source and the checker that proves it, or null when the path is not a mirror. */
export function mirrorFor(projectionPath) {
  for (const [pattern, resolve, checker] of MIRRORS) {
    const match = pattern.exec(projectionPath);
    if (match) return { source: resolve(match), checker };
  }
  return null;
}

async function git(root, args) {
  const { stdout } = await run("git", ["--no-pager", "-C", root, ...args], { maxBuffer: MAX_BUFFER, windowsHide: true });
  return stdout;
}

async function resolveRoot(candidate) {
  try {
    const top = (await git(candidate ?? process.cwd(), ["rev-parse", "--show-toplevel"])).trim();
    return top || fail("REPOSITORY_UNRESOLVED");
  } catch {
    return fail("REPOSITORY_UNRESOLVED");
  }
}

async function runChecker(root, checker) {
  // Only the canonical TH checkout can prove its own distribution mirrors.
  const installation = fileURLToPath(new URL("../../../", import.meta.url));
  if (path.relative(installation, root)) return { name: checker.name, status: "skip" };
  try {
    const script = path.join(installation, checker.argv[0]);
    if (path.relative(script, await realpath(script))) return { name: checker.name, status: "skip" };
    await run(process.execPath, [script, ...checker.argv.slice(1)], {
      cwd: root,
      maxBuffer: MAX_BUFFER,
      timeout: CHECKER_TIMEOUT_MS,
      windowsHide: true,
    });
    return { name: checker.name, status: "pass" };
  } catch (error) {
    const missingRuntime = error?.code === "ENOENT";
    return { name: checker.name, status: missingRuntime ? "skip" : "fail" };
  }
}

// Read the full range before filtering. Passing only destinations to Git
// turns renames into additions and inflates the number of excluded lines.
async function changedFiles(root, range) {
  const fields = (await git(root, [...DIFF, "--numstat", "-z", range, "--"])).split("\0");
  const files = [];
  for (let i = 0; i < fields.length - 1; i++) {
    const [, added, deleted, name] = /^(\d+|-)\t(\d+|-)\t([\s\S]*)$/.exec(fields[i]);
    const from = name ? undefined : fields[++i];
    const path = name || fields[++i];
    const binary = added === "-" || deleted === "-";
    files.push({ path, from, binary, lines: binary ? 0 : Number(added) + Number(deleted) });
  }
  return files;
}

export async function readUnscannablePaths(root, range) {
  return (await changedFiles(root, range)).filter(file => file.binary).map(file => file.path);
}

function suggestedChecks(files, risk) {
  const paths = files.flatMap(file => file.from ? [file.from, file.path] : [file.path]);
  const checks = new Set();
  if (paths.length) checks.add("secrets");
  for (const file of paths) {
    if (/^\.github\/workflows\/[^/]+\.ya?ml$/i.test(file)) checks.add("workflows");
    if (/(^|\/)(package(?:-lock)?\.json|pnpm-lock\.yaml|yarn\.lock|bun\.lockb?|go\.(mod|sum)|requirements[^/]*\.txt|pyproject\.toml|uv\.lock|poetry\.lock|Cargo\.(toml|lock)|pom\.xml|build\.gradle(?:\.kts)?|Gemfile(?:\.lock)?|composer\.(json|lock)|[^/]+\.csproj)$/i.test(file)) checks.add("dependencies");
    if (/\.(?:[cm]?[jt]sx?|py|go|rs|java|kt|cs|rb|php|c|cpp|h|sh|ps1|swift|vue|svelte)$/i.test(file)) {
      checks.add("project-tests");
      checks.add("static-analysis");
    }
  }
  if (risk.applies || checks.has("workflows") || checks.has("dependencies")) checks.add("security");
  return [...checks].sort();
}

/**
 * Read a blob out of the reviewed tree, never the working checkout. Proving mirror equality
 * against whatever happens to be checked out would let a drifted projection pass whenever the
 * checkout is not the reviewed head — the exact case the exclusion must not get wrong.
 */
async function blobAt(root, head, relative) {
  try {
    const { stdout } = await run("git", ["-C", root, "show", `${head}:${relative}`], {
      maxBuffer: MAX_BUFFER,
      windowsHide: true,
      encoding: "buffer",
    });
    return stdout;
  } catch {
    return null;
  }
}

async function bytesEqualAt(root, head, left, right) {
  const [a, b] = await Promise.all([blobAt(root, head, left), blobAt(root, head, right)]);
  return a !== null && b !== null && a.equals(b);
}

export function splitRange(range) {
  const match = RANGE.exec(range ?? "");
  if (!match) fail("ARGUMENT_INVALID");
  return { left: match[1], separator: match[2], right: match[3] };
}

async function resolveCommitted(root, range) {
  const { left, separator, right } = splitRange(range);
  const resolved = [];
  for (const endpoint of [left, right]) {
    try {
      resolved.push((await git(root, ["rev-parse", "--verify", "--end-of-options", `${endpoint}^{commit}`])).trim());
    } catch {
      return fail("RANGE_NOT_COMMITTED");
    }
  }
  let [base, head] = resolved;
  if (separator === "...") {
    let mergeBases;
    try {
      mergeBases = (await git(root, ["merge-base", "--all", base, head])).trim().split(/\r?\n/).filter(Boolean);
    } catch {
      return fail("RANGE_MERGE_BASE_UNSUPPORTED");
    }
    if (mergeBases.length !== 1) fail("RANGE_MERGE_BASE_UNSUPPORTED");
    [base] = mergeBases;
  }
  return { base, head };
}

/**
 * Identifier-aware boundaries: `_` is a word character, so `\b` fails to see `jwt` inside
 * `issue_jwt`. Separator classes also admit the spaced spelling contract prose actually uses.
 */
const OPEN = "(?<![a-z0-9])";
const CLOSE = "(?![a-z0-9])";
const SEP = "[\\s_-]?";

function signal(alternatives) {
  return new RegExp(`${OPEN}(?:${alternatives.join("|")})${CLOSE}`, "i");
}

/** Path signals: a changed path under these contributes advisory risk context. */
const RISK_PATHS = [
  [/(^|\/)\.github\/workflows\//i, "executable-code handling"],
  [/(^|\/)(auth|authn|authz|oauth|permission)[^/]*\.[a-z]+$/i, "authentication, authorization or permissions"],
  [/(^|\/)(session|login|identity)[^/]*\.[a-z]+$/i, "identity or session handling"],
  [/(^|\/)(crypto|tls|ssl|cert)[^/]*\.[a-z]+$/i, "cryptography or transport security"],
  [/(^|\/)(secrets?|credentials?|keystore)[^/]*(\.[a-z]+)?$/i, "credentials or secrets"],
  [/(^|\/)hooks\//i, "security policy/audit enforcement"],
  [/(^|\/)(Dockerfile|entrypoint\.sh)$/i, "executable-code handling"],
];

/** Content signals: matched against every line the change touches, added and removed alike. */
const RISK_CONTENT = [
  [signal(["authenticate", "authoriz\\w*", "permission", "rbac", `access${SEP}control`]), "authentication, authorization or permissions"],
  [signal(["session", "jwt", "bearer", `cookie${SEP}secret`]), "identity or session handling"],
  [signal([`api${SEP}key`, "secret", "credential", "password", "token"]), "credentials or secrets"],
  [signal(["encrypt\\w*", "decrypt\\w*", "cipher", "hmac", "tls", "certificate"]), "cryptography or transport security"],
  [signal(["deserializ\\w*", "unpickle", "sanitiz\\w*", "untrusted"]), "untrusted-input validation or deserialization"],
  [signal(["upload"]), "file upload"],
  [signal([`(?:export|download|dump)${SEP}(?:data|table|records)`]), "data access or export"],
  [signal(["subprocess", `child${SEP}process`, "os\\.system"]), "executable-code handling"],
  [signal([`security${SEP}floor`, "adversary", `audit${SEP}trail`, `policy${SEP}block`, `dev${SEP}guard`]), "security policy/audit enforcement"],
];

export async function readChangedContentByFile(root, range) {
  const diff = await git(root, [...DIFF, "--unified=0", "--src-prefix=a/", "--dst-prefix=b/", range, "--"]);
  const changed = new Map();
  let current = null;
  let previousPath = null;
  let inHunks = false;
  for (const line of diff.split("\n")) {
    if (line.startsWith("diff --git ")) {
      current = null;
      previousPath = null;
      inHunks = false;
      continue;
    }
    if (line.startsWith("@@")) {
      inHunks = true;
      continue;
    }
    if (!inHunks) {
      if (line.startsWith("--- ")) {
        previousPath = line.startsWith("--- a/") ? line.slice("--- a/".length).trim() : null;
      } else if (line.startsWith("+++ ")) {
        // A whole-file deletion reads `+++ /dev/null`. Attributing its removed lines to the path
        // the file had is what keeps deleting a control from being quieter than editing it out.
        current = line.startsWith("+++ b/") ? line.slice("+++ b/".length).trim() : previousPath;
      }
      continue;
    }
    if (current !== null && (line.startsWith("+") || line.startsWith("-"))) {
      changed.set(current, `${changed.get(current) ?? ""}\n${line}`);
    }
  }
  return changed;
}

/**
 * Prose files carry contract text, so a code-level lexicon hit inside one is a word, not a control.
 * Only the policy category is derivable from prose; every other category needs a non-prose file.
 */
const PROSE = /\.(md|markdown|txt|rst|adoc)$/i;
const PROSE_CATEGORY = "security policy/audit enforcement";

function contentCategories(filePath, addedText) {
  const prose = PROSE.test(filePath);
  const found = [];
  for (const [pattern, category] of RISK_CONTENT) {
    if (prose && category !== PROSE_CATEGORY) continue;
    if (pattern.test(addedText)) found.push(category);
  }
  return found;
}

export function classifyRiskSignals(changedSurface, addedByFile, unscannable = []) {
  const categories = new Set();
  for (const entry of changedSurface) {
    for (const [pattern, category] of RISK_PATHS) {
      if (pattern.test(entry.path) || (entry.from && pattern.test(entry.from))) categories.add(category);
    }
  }
  for (const [filePath, addedText] of addedByFile) {
    for (const category of contentCategories(filePath, addedText)) categories.add(category);
  }
  const reasons = [...categories].sort();
  const ambiguous = unscannable.length > 0;
  const parts = ambiguous
    ? [...reasons, `unscannable content in ${unscannable.length} path(s)`]
    : reasons;
  return {
    applies: parts.length > 0,
    reason: parts.length > 0 ? parts.join("; ") : null,
    categories: reasons,
    ambiguous,
    unscannable_paths: unscannable.slice(0, 32),
  };
}

// Direct Markdown plans list acceptance criteria as one top-level item per line.
function acceptanceCriteria(markdown) {
  const criteria = [];
  let fence = null;
  let inSection = false;
  for (const line of markdown.split(/\r?\n/)) {
    const marker = /^ {0,3}(`{3,}|~{3,})(.*)$/.exec(line);
    if (fence !== null) {
      if (marker && marker[1].startsWith(fence) && marker[2].trim() === "") fence = null;
      continue;
    }
    if (marker) {
      fence = marker[1];
      continue;
    }
    if (/^ {0,3}#{1,2}[ \t]+/.test(line)) {
      if (inSection) break;
      inSection = /^ {0,3}##[ \t]+Acceptance criteria(?:[ \t]+#+)?[ \t]*$/i.test(line);
      continue;
    }
    if (!inSection) continue;
    const item = /^(?:[-+*]|\d+[.)])[ \t]+(.+)$/.exec(line);
    const text = item?.[1].trim().replace(/^\[[ xX]\](?:[ \t]+|$)/, "");
    if (text) criteria.push(text);
    if (criteria.length > MAX_CRITERIA) fail("CRITERIA_TOO_MANY");
  }
  return criteria;
}

/** Read only a regular Markdown blob from the immutable target being reviewed. */
async function bindWrittenIntent(root, head, relative) {
  if (relative === undefined) return [];
  if (!isCanonicalRepoRelativePath(relative) || !relative.toLowerCase().endsWith(".md") || /[\r\n\t]/.test(relative)) {
    fail("ARGUMENT_INVALID");
  }
  let markdown;
  try {
    const entry = await git(root, ["--literal-pathspecs", "ls-tree", "-rz", "--full-tree", head, "--", relative]);
    const blob = /^100(?:644|755) blob ([a-f0-9]{40,64})\t([^\0]+)\0$/.exec(entry);
    if (blob?.[2] !== relative) fail("CRITERIA_FILE_UNAVAILABLE");
    markdown = await git(root, ["cat-file", "blob", blob[1]]);
  } catch {
    return fail("CRITERIA_FILE_UNAVAILABLE");
  }
  const criteria = acceptanceCriteria(markdown);
  if (criteria.length === 0) fail("CRITERIA_EMPTY");
  return criteria.map((text) => ({ text, provenance: "written-intent", source: relative }));
}

export function isCanonicalRepoRelativePath(file) {
  if (typeof file !== "string" || file.length === 0) return false;
  if (file.startsWith("/") || /^[A-Za-z]:/.test(file) || file.includes("\\") || file.includes("\0")) return false;
  return file.split("/").every((segment) => segment.length > 0 && segment !== "." && segment !== "..");
}

/** A changed path is excludable only when it is byte-identical, in the reviewed tree, to its source. */
export async function provenMirrors(root, head, paths) {
  const proven = [];
  for (const candidate of paths) {
    const mirror = mirrorFor(candidate);
    if (mirror === null) continue;
    if (await bytesEqualAt(root, head, candidate, mirror.source)) proven.push({ path: candidate, ...mirror });
  }
  return proven;
}

export async function computeReviewSurface(input) {
  try {
    if (typeof input?.range !== "string" || input.range.length === 0) fail("ARGUMENT_INVALID");
    const root = await resolveRoot(input.repoRoot);
    const { base, head } = await resolveCommitted(root, input.range);
    const range = `${base}..${head}`;
    const criteria = await bindWrittenIntent(root, head, input.criteriaPath);
    const files = await changedFiles(root, range);
    const paths = files.map(file => file.path);
    const results = await Promise.all(CHECKERS.map(checker => runChecker(root, checker)));
    const withholding = results.filter(result => result.status !== "pass");
    const proven = withholding.length ? [] : await provenMirrors(root, head, paths);
    const excludedPaths = new Set(proven.map(entry => entry.path));
    const binary = files.filter(file => file.binary).map(file => file.path);
    let content;
    try {
      content = await readChangedContentByFile(root, range);
    } catch (error) {
      if (error.code !== "ERR_CHILD_PROCESS_STDIO_MAXBUFFER") throw error;
      // Keep file-level evidence available for large changes.
      content = null;
    }
    const risk = classifyRiskSignals(files, content ?? new Map(), binary);
    if (!content) {
      risk.ambiguous = true;
      risk.applies = true;
      risk.reason = "Patch exceeds the read budget. Inspect focused diffs.";
    }
    return {
      schema_version: REVIEW_SURFACE_SCHEMA_VERSION,
      kind: "team_harness_review_surface",
      verdict: "pass",
      error_code: null,
      checkers: results,
      reviewed_base: base,
      reviewed_head: head,
      criteria,
      risk_signals: risk,
      suggested_checks: suggestedChecks(files, risk),
      excluded: proven.map((entry) => ({ ...entry, provenance: "byte-identical-mirror" })),
      // `literal` disables glob and magic-character interpretation, so a path containing a
      // metacharacter excludes itself and nothing else.
      pathspec: [...excludedPaths].map((value) => `:(literal,exclude)${value}`),
      excluded_line_count: files.reduce((sum, file) => sum + (excludedPaths.has(file.path) ? file.lines : 0), 0),
      changed_path_count: paths.length,
      fully_verified: paths.length > 0 && excludedPaths.size === paths.length,
      withheld_by: withholding.map(result => `${result.name}:${result.status}`),
    };
  } catch (error) {
    return {
      schema_version: REVIEW_SURFACE_SCHEMA_VERSION,
      kind: "team_harness_review_surface",
      verdict: "fail",
      error_code: ERROR_CODES.has(error?.message) ? error.message : "INTERNAL_ERROR",
      checkers: [],
      excluded: [],
      pathspec: [],
      excluded_line_count: 0,
      changed_path_count: 0,
      fully_verified: false,
      withheld_by: [],
    };
  }
}

function parseCli(argv) {
  if (argv.length % 2 !== 0) return null;
  const keys = { "--repo-root": "repoRoot", "--range": "range", "--criteria": "criteriaPath" };
  const parsed = {};
  for (let index = 0; index < argv.length; index += 2) {
    const key = keys[argv[index]];
    if (key === undefined || Object.hasOwn(parsed, key) || !argv[index + 1]) return null;
    parsed[key] = argv[index + 1];
  }
  return parsed;
}

if (isDirectExecution(import.meta.url)) {
  const result = await computeReviewSurface(parseCli(process.argv.slice(2)) ?? {});
  process.stdout.write(`${JSON.stringify(result)}\n`);
  if (result.verdict !== "pass") process.exitCode = 1;
}
