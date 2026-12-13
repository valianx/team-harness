export function projectedSkillName(name, runtime) {
  // OpenCode has a flat skill namespace; leave the upstream Sentry name intact.
  return runtime === "opencode" && name === "find-bugs" ? "th-find-bugs" : name;
}

export function projectSkillLinks(markdown, runtime) {
  if (runtime !== "opencode") return markdown;
  // Keep relative TH method links in the same namespace as their native skill.
  return markdown.replace(/(\]\(<?(?:\.\.\/)+)find-bugs(?=\/)/g,
    (_match, prefix) => `${prefix}${projectedSkillName("find-bugs", runtime)}`);
}
