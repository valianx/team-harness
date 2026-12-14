#!/usr/bin/env node
/** Compatibility commands for older package and summary consumers. */

import { execFile } from "node:child_process";
import { readFile } from "node:fs/promises";
import process from "node:process";
import { promisify } from "node:util";
import { isDirectExecution } from "../../validate/scripts/cli-entrypoint.mjs";

import { computeReviewSurface, isCanonicalRepoRelativePath, splitRange } from "./review-surface.mjs";
export { classifyRiskSignals, classifyRiskSignals as classifyFloor, readChangedContentByFile, readUnscannablePaths } from "./review-surface.mjs";

export const REVIEW_FAN_SCHEMA_VERSION = 1;

const run = promisify(execFile);

const MAX_DIFF_BYTES = 4 * 1024 * 1024;
const MAX_CHANGED_PATHS = 4096;
const MAX_RETURNS = 32;
const SHA = /^[0-9a-f]{7,40}$/;

export const LENSES = ["tester", "qa", "security", "adversary"];

export const ERROR_CODES = new Set([
  "ARGUMENT_INVALID",
  "REPOSITORY_UNRESOLVED",
  "WORKTREE_NOT_CLEAN",
  "RANGE_NOT_COMMITTED",
  "RANGE_MERGE_BASE_UNSUPPORTED",
  "CHANGED_SURFACE_EMPTY",
  "CHANGED_SURFACE_TOO_LARGE",
  "CRITERIA_FILE_UNAVAILABLE",
  "CRITERIA_EMPTY",
  "CRITERIA_TOO_MANY",
  "SCOPE_FULL_REFUSED",
  "PACKAGE_INVALID",
  "RETURNS_INVALID",
  "INTERNAL_ERROR",
]);

function fail(code) {
  throw new Error(ERROR_CODES.has(code) ? code : "INTERNAL_ERROR");
}

function object(value) {
  return value !== null && typeof value === "object" && !Array.isArray(value);
}

async function git(root, args) {
  const { stdout } = await run("git", ["-C", root, ...args], {
    maxBuffer: MAX_DIFF_BYTES,
    windowsHide: true,
  });
  return stdout;
}

async function resolveRepositoryRoot(candidate) {
  const base = candidate ?? process.cwd();
  try {
    const top = (await git(base, ["rev-parse", "--show-toplevel"])).trim();
    if (!top) fail("REPOSITORY_UNRESOLVED");
    return top;
  } catch {
    return fail("REPOSITORY_UNRESOLVED");
  }
}

async function assertCleanTree(root) {
  const status = await git(root, ["status", "--porcelain=v1", "--untracked-files=all"]);
  if (status.trim().length > 0) fail("WORKTREE_NOT_CLEAN");
}

async function readChangedSurface(root, range) {
  const fields = (await git(root, ["diff", "--no-ext-diff", "--no-textconv", "--find-renames", "--name-status", "-z", range, "--"])).split("\0");
  const surface = [];
  for (let i = 0; i < fields.length - 1; i++) {
    const change = fields[i][0].toLowerCase();
    if (change === "r" || change === "c") i++;
    surface.push({ path: fields[++i], change });
  }
  if (!surface.length) fail("CHANGED_SURFACE_EMPTY");
  if (surface.length > MAX_CHANGED_PATHS) fail("CHANGED_SURFACE_TOO_LARGE");
  return surface;
}

function normalizeLenses(value) {
  const requested = (value ?? "").split(",").map((entry) => entry.trim()).filter(Boolean);
  if (requested.length === 0 || requested.some((lens) => !LENSES.includes(lens))) fail("ARGUMENT_INVALID");
  return [...new Set(requested)].sort();
}

function resolveScope(priorAnchor, requestedScope) {
  if (requestedScope !== undefined && !["full", "delta"].includes(requestedScope)) fail("ARGUMENT_INVALID");
  if (priorAnchor === undefined) {
    // A delta needs an anchor to bound it; honouring the word alone would emit a full package
    // under a delta label, which is the opposite of what the caller asked for.
    if (requestedScope === "delta") fail("ARGUMENT_INVALID");
    return { kind: "full", prior_anchor: null };
  }
  if (!SHA.test(priorAnchor)) fail("ARGUMENT_INVALID");
  if (requestedScope === "full") fail("SCOPE_FULL_REFUSED");
  return { kind: "delta", prior_anchor: priorAnchor };
}

async function buildPackage(input) {
  const root = await resolveRepositoryRoot(input.repoRoot);
  await assertCleanTree(root);
  const scope = resolveScope(input.priorAnchor, input.scope);
  const requestedRange = scope.kind === "delta" ? `${scope.prior_anchor}..${splitRange(input.range).right}` : input.range;
  const evidence = await computeReviewSurface({ repoRoot: root, range: requestedRange, criteriaPath: input.criteriaPath });
  if (evidence.verdict !== "pass") fail(evidence.error_code);
  const { reviewed_base: base, reviewed_head: head, criteria, risk_signals: riskSignals, ...surface } = evidence;
  const range = `${base}..${head}`;
  const allChanged = await readChangedSurface(root, range);
  const excluded = new Set(surface.excluded.map(entry => entry.path));
  const changedSurface = allChanged.filter(entry => !excluded.has(entry.path));
  const requested = normalizeLenses(input.lens);
  const coordinateBlock = { commit_or_range: range, base, head, source: "derived" };
  const draft = {
    mode: "inline-review",
    repository_root: root,
    coordinates: coordinateBlock,
    scope: {
      kind: scope.kind,
      prior_anchor: scope.prior_anchor,
      paths: changedSurface.map((entry) => entry.path),
      // Every path the range touched, exclusions included: a blocker naming an excluded path is
      // still inside the reviewed range and must not be demoted for being off the review surface.
      range_paths: allChanged.map((entry) => entry.path),
    },
    criteria,
    changed_surface: changedSurface,
    requested_lenses: requested,
    // Risk signals are advisory. Only the requested lenses are required.
    required_lenses: requested.slice(),
    risk_signals: riskSignals,
    review_surface: { ...surface, reviewed_head: head, excluded_file_count: excluded.size },
    read_only: true,
  };
  return {
    ...draft,
    // Every changed path proven by a green checker: a real state, not an empty change set, and
    // not a surface to dispatch lenses over.
    fully_verified: allChanged.length > 0 && changedSurface.length === 0,
  };
}

/** The verdict vocabulary is the shared contract's, not a local one. */
const VERDICTS = ["pass", "concerns", "fail", "not-run"];

/**
 * A return needs only what carries the lens's judgment: which lens, what it concluded, and
 * whether it finished. Nothing here correlates the return to a dispatch — that is the
 * coordinator's own bookkeeping, and requiring an agent to echo it back would let a missing
 * identifier discard findings the lens actually produced.
 */
function validReturn(value) {
  return object(value) &&
    LENSES.includes(value.lens) &&
    VERDICTS.includes(value.verdict) &&
    (value.findings === undefined || Array.isArray(value.findings)) &&
    (value.disagreements === undefined || (Array.isArray(value.disagreements) &&
      value.disagreements.every(entry => object(entry) &&
        typeof entry.claim === "string" && entry.claim.trim().length > 0 &&
        typeof entry.blocking === "boolean" &&
        (entry.with === undefined || typeof entry.with === "string"))));
}

function locationPath(location) {
  if (typeof location !== "string" || location.length === 0) return null;
  // The shared contract uses `path:line`. Keep a path-only value usable for
  // older returns and split only a numeric trailing line component so a literal
  // colon in a repository path is not lost.
  const match = /^(.*?):\d+(?::\d+)?$/.exec(location);
  return (match ? match[1] : location).trim() || null;
}

function validLocationLine(line) {
  return (typeof line === "number" && Number.isInteger(line) && line > 0)
    || (typeof line === "string" && /^[1-9]\d*$/.test(line));
}

/** Normalize the location shapes used by the shared contract and older returns. */
function normalizeFindingLocation(value, line) {
  if (object(value)) {
    const file = value.path ?? value.file;
    return normalizeFindingLocation(file, value.line);
  }
  if (typeof value !== "string") return value;
  if (line === undefined || line === null) return value;
  // Keep an invalid line as an object so findingLocationIssues reports it instead of
  // mistaking a malformed return for a repository path containing a literal colon.
  return validLocationLine(line) ? `${value}:${line}` : { path: value, line };
}

function rawFindingLocations(entry) {
  const legacy = Array.isArray(entry?.files)
    ? entry.files
    : entry?.file === undefined ? [] : [entry.file];
  const locations = Array.isArray(entry?.locations) ? entry.locations : [];
  const path = entry?.path === undefined ? [] : [entry.path];
  const evidence = Array.isArray(entry?.evidence)
    // `evidence` may contain free explanatory text. Only an object that explicitly names a
    // path/file contributes a location; free evidence must not be demoted as an out-of-scope path.
    ? entry.evidence
      .filter((item) => object(item) && (Object.hasOwn(item, "path") || Object.hasOwn(item, "file")))
      .map((item) => normalizeFindingLocation(item))
    : [];
  return [
    ...legacy.map((location) => normalizeFindingLocation(location, entry?.line)),
    ...locations.map((location) => normalizeFindingLocation(location)),
    ...path.map((location) => normalizeFindingLocation(location, entry?.line)),
    ...evidence,
  ];
}

/** Return locations that cannot be interpreted as canonical repository-relative paths. */
export function findingLocationIssues(entry) {
  return rawFindingLocations(entry).filter((location) => !isCanonicalRepoRelativePath(locationPath(location)));
}

/** Read the current locations format and older file/files/path/evidence returns. */
export function findingFiles(entry) {
  const paths = rawFindingLocations(entry).map(locationPath).filter((file) => file !== null);
  return [...new Set(paths)];
}

/**
 * The floor over the shared contract's severity vocabulary. `blocker` and `high` are blockers;
 * the rest ride as concerns. An absent or unrecognized severity remains a blocker, so a
 * malformed return cannot demote itself below the floor.
 */
const BLOCKING_SEVERITIES = new Set(["blocker", "high"]);
const SUB_FLOOR_SEVERITIES = new Set(["medium", "low", "info"]);

export function belowFloor(entry) {
  return typeof entry?.severity === "string" && SUB_FLOOR_SEVERITIES.has(entry.severity);
}

function isOutsideRange(entry, inScope) {
  const locations = rawFindingLocations(entry);
  // Empty or malformed locations cannot establish that a finding is out of scope.
  return locations.length > 0 && locations.every((location) => {
    const file = locationPath(location);
    return isCanonicalRepoRelativePath(file) && !inScope.has(file);
  });
}

/** A finding below the floor, or outside a delta package's range, is a concern, never a blocker. */
export function partitionFindings(pkg, findings) {
  const inScope = pkg.scope.kind === "delta" ? new Set(pkg.scope.range_paths ?? pkg.scope.paths) : null;
  const blockers = [];
  const concerns = [];
  for (const entry of findings) {
    if (belowFloor(entry) || (inScope !== null && isOutsideRange(entry, inScope))) concerns.push(entry);
    else blockers.push(entry);
  }
  return { blockers, concerns, blocking_severities: [...BLOCKING_SEVERITIES] };
}

/**
 * A finding the authored criteria anticipated closes by executing that criterion's oracle.
 * A finding with no unambiguous criterion mapping remains unknown for Main to
 * judge; it is not automatically a defect in the authored spec.
 */
export function classifyCoverage(pkg, finding) {
  const criteria = Array.isArray(pkg.criteria) ? pkg.criteria : [];
  const declared = typeof finding?.criterion === "string" ? finding.criterion.trim().toLowerCase() : null;
  if (declared === null || declared.length === 0) return { coverage: "unknown", criterion: null, source: null };
  const texts = criteria.map((entry) => ({ entry, text: String(entry?.text ?? "").trim().toLowerCase() })).filter((item) => item.text.length > 0);
  const exact = texts.filter((item) => item.text === declared);
  // Containment is a fallback, and only when it picks out exactly one criterion: binding a
  // finding to the first criterion that happens to share a substring names the wrong requirement.
  const candidates = exact.length > 0
    ? exact
    : texts.filter((item) => item.text.includes(declared) || declared.includes(item.text));
  if (candidates.length !== 1) return { coverage: "unknown", criterion: null, source: null };
  const match = candidates[0].entry;
  return { coverage: "covered", criterion: match.text, source: match.source ?? null };
}

/** Disagreements a lens marked blocking. The contract makes an unresolved one non-pass. */
function blockingDisagreements(entry) {
  return (entry.disagreements ?? []).filter((item) => item?.blocking === true);
}

/**
 * Stable serialization lets consolidation sort evidence without depending on
 * arrival order. Duplicates intentionally remain duplicates: they are evidence
 * from separate returns, even when their payloads are identical.
 */
function stableSerialize(value) {
  if (Array.isArray(value)) return `[${value.map(stableSerialize).join(",")}]`;
  if (object(value)) {
    return `{${Object.keys(value).sort().map((key) => `${JSON.stringify(key)}:${stableSerialize(value[key])}`).join(",")}}`;
  }
  return JSON.stringify(value);
}

const FINDING_SEVERITY_RANK = new Map([
  ["info", 0],
  ["low", 1],
  ["medium", 2],
  ["high", 3],
  ["blocker", 4],
]);

function returnRank(entry) {
  // Missing/non-terminal status is the most serious return state. A pass with
  // a high/blocker finding still outranks a pass with only a medium finding,
  // which removes the old equal-rank/order dependency.
  const statusRank = entry.lens_status === "complete" ? 0 : 100;
  const verdictRank = { pass: 0, concerns: 20, "not-run": 30, fail: 40 }[entry.verdict] ?? 40;
  const disagreementRank = blockingDisagreements(entry).length > 0 ? 10 : 0;
  const findings = Array.isArray(entry.findings) ? entry.findings : [];
  const severityRank = findings.reduce((max, finding) => {
    const value = typeof finding?.severity === "string" ? FINDING_SEVERITY_RANK.get(finding.severity) : undefined;
    // Unknown severity remains fail-closed and therefore ranks above a known blocker.
    return Math.max(max, value === undefined ? 5 : value);
  }, 0);
  return statusRank + verdictRank + disagreementRank + severityRank;
}

function aggregateLensReturns(entries) {
  const ranked = entries
    .map((entry, index) => ({ entry, index, rank: returnRank(entry), key: stableSerialize(entry) }))
    .sort((left, right) => right.rank - left.rank || left.key.localeCompare(right.key) || left.index - right.index);
  const representative = ranked[0].entry;
  const findings = entries.flatMap((entry) => Array.isArray(entry.findings) ? entry.findings : [])
    .sort((left, right) => stableSerialize(left).localeCompare(stableSerialize(right)));
  const disagreements = entries.flatMap((entry) => Array.isArray(entry.disagreements) ? entry.disagreements : [])
    .sort((left, right) => stableSerialize(left).localeCompare(stableSerialize(right)));
  return {
    ...representative,
    findings,
    disagreements,
    source_returns: entries.slice().sort((left, right) => stableSerialize(left).localeCompare(stableSerialize(right))),
  };
}

/**
 * Return the lenses selected by the package while accepting both current and historical fields.
 * Selection is context for Main; it never gives a lens authority over closure or publication.
 */
function selectedLenses(pkg) {
  return [...new Set([
    ...(Array.isArray(pkg.required_lenses) ? pkg.required_lenses : []),
    ...(Array.isArray(pkg.requested_lenses) ? pkg.requested_lenses : []),
    ...(Array.isArray(pkg.recommended_lenses) ? pkg.recommended_lenses : []),
  ])].sort();
}

/**
 * Summarize lens evidence without deciding whether the work is ready to publish.
 *
 * Every return remains in a lens group and every finding is retained. Missing, incomplete,
 * failed or disputed evidence is an observation for Main to judge; it is not a closure rule.
 */
export function reviewSummary(pkg, returns) {
  const observations = [];
  const byLens = new Map();
  const extra = [];
  const selected = selectedLenses(pkg);
  for (const entry of returns) {
    if (!selected.includes(entry.lens)) extra.push(entry);
    const group = byLens.get(entry.lens) ?? [];
    group.push(entry);
    byLens.set(entry.lens, group);
  }

  const concerns = [];
  const covered = [];
  const unknownCoverage = [];
  const lensResults = [];
  for (const [lens, entries] of byLens) {
    const entry = aggregateLensReturns(entries);
    const split = partitionFindings(pkg, entry.findings ?? []);
    concerns.push(...split.concerns);
    for (const blocker of split.blockers) {
      const classified = { ...classifyCoverage(pkg, blocker), lens, finding: blocker };
      (classified.coverage === "covered" ? covered : unknownCoverage).push(classified);
    }
    lensResults.push({ lens, outcome: entry, returns: entries });
    for (const original of entries) {
      // These observations describe evidence for Main; they do not hold publication by
      // themselves. An absent status is still recorded as an incomplete response.
      if (original.lens_status !== "complete") {
        observations.push(`lens ${lens} did not finish (${original.lens_status ?? "no lens_status"})`);
      }
      const disputed = blockingDisagreements(original);
      if (disputed.length > 0) {
        observations.push(`lens ${lens} left ${disputed.length} blocking disagreement(s) unresolved`);
      }
      if (original.verdict !== "pass") observations.push(`lens ${lens} returned ${original.verdict}`);
    }
    if (split.blockers.length > 0) observations.push(`lens ${lens} returned ${split.blockers.length} blocker(s)`);
  }
  const missing = selected.filter((lens) => !byLens.has(lens));
  for (const lens of missing) observations.push(`selected lens ${lens} returned nothing`);
  return {
    lens_results: lensResults.sort((left, right) => left.lens.localeCompare(right.lens)),
    missing,
    observations: observations.sort(),
    concerns: concerns.sort((left, right) => stableSerialize(left).localeCompare(stableSerialize(right))),
    covered: covered.sort((left, right) => stableSerialize(left).localeCompare(stableSerialize(right))),
    unknown_coverage: unknownCoverage.sort((left, right) => stableSerialize(left).localeCompare(stableSerialize(right))),
    unrequested: extra.slice().sort((left, right) => stableSerialize(left).localeCompare(stableSerialize(right))),
  };
}

// Source-compatible function alias. The returned object is a factual summary, never a gate.
export const gateDecision = reviewSummary;

async function readJson(target, code) {
  try {
    return JSON.parse(await readFile(target, "utf8"));
  } catch {
    return fail(code);
  }
}

async function runSummary(input) {
  const pkg = await readJson(input.package, "PACKAGE_INVALID");
  const lensFields = ["required_lenses", "requested_lenses", "recommended_lenses"];
  const validPaths = (value) => Array.isArray(value)
    && value.every((entry) => typeof entry === "string" && entry.length > 0);
  const validScope = object(pkg?.scope)
    && ["full", "delta"].includes(pkg.scope.kind)
    && validPaths(pkg.scope.paths)
    && (pkg.scope.range_paths === undefined || validPaths(pkg.scope.range_paths));
  if (!object(pkg) || !object(pkg.scope)
    || !lensFields.some((field) => Array.isArray(pkg[field]))
    || !validScope
    || selectedLenses(pkg).some((lens) => !LENSES.includes(lens))) fail("PACKAGE_INVALID");
  const returns = await readJson(input.returns, "RETURNS_INVALID");
  if (!Array.isArray(returns) || returns.length > MAX_RETURNS || !returns.every(validReturn)) fail("RETURNS_INVALID");
  return { summary: reviewSummary(pkg, returns) };
}

function result(kind, payload, error = null) {
  return {
    schema_version: REVIEW_FAN_SCHEMA_VERSION,
    kind,
    verdict: error === null ? "pass" : "fail",
    error_code: error,
    ...payload,
  };
}

export async function runReviewFan(input) {
  const subcommand = input?.subcommand;
  try {
    if (subcommand === "package") {
      return result("team_harness_inline_review_package", { package: await buildPackage(input) });
    }
    if (subcommand === "gate" || subcommand === "summary") {
      return result("team_harness_inline_review_summary", await runSummary(input));
    }
    return fail("ARGUMENT_INVALID");
  } catch (error) {
    const code = ERROR_CODES.has(error?.message) ? error.message : "INTERNAL_ERROR";
    const kind = subcommand === "gate" || subcommand === "summary"
      ? "team_harness_inline_review_summary"
      : "team_harness_inline_review_package";
    return result(kind, {}, code);
  }
}

const KEYS = {
  "--repo-root": "repoRoot",
  "--range": "range",
  "--lens": "lens",
  "--criteria": "criteriaPath",
  "--prior-anchor": "priorAnchor",
  "--scope": "scope",
  "--package": "package",
  "--returns": "returns",
};

function parseCli(argv) {
  const [subcommand, ...rest] = argv;
  if (!["package", "gate", "summary"].includes(subcommand) || rest.length % 2 !== 0) return null;
  const parsed = { subcommand };
  for (let index = 0; index < rest.length; index += 2) {
    const key = KEYS[rest[index]];
    if (key === undefined || Object.hasOwn(parsed, key) || !rest[index + 1]) return null;
    parsed[key] = rest[index + 1];
  }
  return parsed;
}

if (isDirectExecution(import.meta.url)) {
  const parsed = parseCli(process.argv.slice(2));
  const output = await runReviewFan(parsed ?? {});
  process.stdout.write(`${JSON.stringify(output)}\n`);
  if (output.verdict !== "pass") process.exitCode = 1;
}
