"use strict";

const get = id => document.getElementById(id);
const make = (tag, text, className) => {
  const node = document.createElement(tag);
  node.textContent = text;
  if (className) node.className = className;
  return node;
};

const labels = {
  demo: "Simulated data", run: "Run", environment: "Environment", date: "Date",
  total: "Total cases", passed: "Passed", failed: "Failed", blocked: "Blocked",
  unverified: "Unverified", incomplete: "Incomplete coverage", success: "All checks passed",
  failure: "Failures detected", requirements: "Requirements", of: "of",
  search: "Search by name or ID", status: "Result", origin: "Origin", layer: "Layer",
  allStatus: "All results", allOrigin: "All origins", allLayer: "All layers",
  requested: "Requested", discovered: "During development", edge: "Agent edge case",
  api: "Backend", ui: "Frontend", flow: "Integrated", name: "Requirement",
  expected: "Expected", observed: "Observed", evidence: "Evidence",
  missing: "Not recorded", empty: "No matching results", clear: "Clear filters",
  invalid: "Invalid report", noData: "No required cases",
  additional: "Additional results outside the selection"
};
const statuses = ["passed", "failed", "blocked", "unverified"];
const origins = ["requested", "discovered", "edge"];
const layers = ["api", "ui", "flow"];
const marks = {passed: "✓", failed: "×", blocked: "−", unverified: "?"};
const present = value => typeof value === "string" && value.trim().length > 0;
const normalize = value => value.normalize("NFD").replace(/\p{M}/gu, "").toLowerCase();

function summarize(report) {
  const results = new Map();
  for (const item of report.cases) {
    if (!present(item.id) || results.has(item.id) || !present(item.name) ||
        !origins.includes(item.origin) || !layers.includes(item.layer)) throw Error("Invalid case");
    const documented = [item.expected, item.observed, item.evidence].every(present);
    const status = item.status === "error" ? "blocked" :
      !statuses.includes(item.status) || (item.status === "passed" && !documented)
        ? "unverified" : item.status;
    results.set(item.id, {...item, status});
  }

  // Compare against the original selection, independently of collected outcomes.
  const required = new Set(report.requiredIds);
  if (!Array.isArray(report.requiredIds) || required.size !== report.requiredIds.length)
    throw Error("Invalid selection");
  const cases = [];
  for (const id of required) {
    if (!present(id)) throw Error("Invalid identity");
    cases.push(results.get(id) || {id, status: "unverified"});
    results.delete(id);
  }
  const totals = { total: cases.length };
  for (const key of statuses) totals[key] = cases.filter(item => item.status === key).length;
  const verdict = totals.failed ? "failure" :
    totals.total && totals.passed === totals.total ? "success" : "incomplete";
  return {cases, additional: [...results.values()], totals, verdict};
}

function render(report) {
  const {cases, additional, totals, verdict} = summarize(report);
  const t = {...labels, ...report.labels};
  document.documentElement.lang = report.lang || "en";
  get("demo").hidden = report.demo === false;
  get("demo").textContent = t.demo;
  for (const key of ["run", "environment", "date"]) {
    const field = make("span", "");
    field.append(make("span", t[key]), make("strong", report[key] || t.missing));
    get("meta").append(field);
  }
  const state = {failure: "failed", success: "passed", incomplete: "blocked"}[verdict];
  get("verdict").className = state;
  get("verdict").replaceChildren(mark(state), document.createTextNode(t[verdict]));
  for (const [key, count] of Object.entries(totals)) {
    const metric = make("div", "", key);
    const caption = make("span", t[key]);
    if (key !== "total") caption.prepend(mark(key));
    metric.append(caption, make("strong", count));
    get("metrics").append(metric);
    if (key !== "total" && count) {
      const segment = make("span", "", key);
      segment.style.flex = count;
      get("bar").append(segment);
    }
  }

  get("requirements").textContent = t.requirements;
  get("search").placeholder = t.search;
  get("search").setAttribute("aria-label", t.search);
  const filters = {status: statuses, origin: origins, layer: layers};
  for (const [key, values] of Object.entries(filters)) {
    const select = get(key);
    select.setAttribute("aria-label", t[key]);
    select.add(new Option(t["all" + key[0].toUpperCase() + key.slice(1)], ""));
    for (const value of values) select.add(new Option(t[value], value));
  }
  for (const key of ["name", "origin", "layer", "status"]) {
    document.querySelector(".columns").append(make("span", t[key]));
  }
  const first = cases.find(item => item.status === "failed") || cases.find(item => item.status !== "passed");
  function resultRow(item) {
    const details = document.createElement("details");
    details.open = item === first;
    const summary = make("summary", "", "row");
    const title = make("span", "", "title");
    title.append(make("code", item.id), make("strong", item.name || t.missing));
    const badge = make("span", t[item.status + "Case"] || t[item.status], "badge " + item.status);
    badge.prepend(mark(item.status));
    const origin = make("span", t[item.origin] || t.missing, "origin");
    const layer = make("span", t[item.layer] || t.missing, "layer");
    summary.append(title, origin, layer, badge);
    const info = document.createElement("dl");
    for (const key of ["expected", "observed", "evidence"]) {
      const group = make("div", "");
      group.append(make("dt", t[key]), make("dd", item[key] || t.missing));
      info.append(group);
    }
    details.append(summary, info);
    return details;
  }
  if (additional.length) {
    get("extra-heading").textContent = t.additional;
    for (const item of additional) get("additional").querySelector(".list").append(resultRow(item));
    get("additional").hidden = false;
  }
  const rows = cases.map(item => {
    const details = resultRow(item);
    get("results").append(details);
    return {details, item, text: normalize(item.id + " " + (item.name || t.missing))};
  });
  function filter() {
    const query = normalize(get("search").value.trim());
    let visible = 0;
    for (const {details, item, text} of rows) {
      details.hidden = !text.includes(query) || Object.keys(filters).some(key =>
        get(key).value && item[key] !== get(key).value);
      if (!details.hidden) visible++;
    }
    get("count").textContent = [visible, t.of, cases.length].join(" ");
    get("empty").hidden = visible > 0;
  }
  get("filters").addEventListener("input", filter);
  get("empty").querySelector("p").textContent = cases.length ? t.empty : t.noData;
  const clear = get("empty").querySelector("button");
  clear.hidden = !cases.length;
  clear.textContent = t.clear;
  clear.onclick = () => {
    for (const control of get("filters").querySelectorAll("input,select")) control.value = "";
    filter();
    get("search").focus();
  };
  filter();
}

function mark(status) {
  const icon = make("span", marks[status], "mark");
  icon.setAttribute("aria-hidden", "true");
  return icon;
}

if (typeof document === "undefined") {
  module.exports = {summarize};
} else {
  try {
    render(JSON.parse(get("report").textContent));
  } catch {
    get("verdict").className = "failed";
    get("verdict").textContent = labels.invalid;
    get("filters").hidden = true;
  }
}
