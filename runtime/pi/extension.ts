import { Type } from "@earendil-works/pi-ai";
import { defineTool, getAgentDir, type ExtensionAPI } from "@earendil-works/pi-coding-agent";
import { inspectPiWorkspace } from "./context.mjs";
import { readSettings } from "./settings.mjs";

export default function extension(pi: ExtensionAPI) {
  pi.registerTool(defineTool({
    name: "th_workspace_context",
    label: "TH workspace context",
    description: "Read the retained workspace binding and active Team Harness workspace preference in this Pi session.",
    parameters: Type.Object({}, { additionalProperties: false }),
    async execute(_id, _params, _signal, _update, ctx) {
      try {
        const settings = await readSettings(getAgentDir());
        const context = inspectPiWorkspace(settings, ctx.sessionManager.getBranch());
        return { content: [{ type: "text", text: JSON.stringify(context) }], details: context };
      } catch {
        return {
          isError: true,
          content: [{ type: "text", text: "Team Harness workspace settings could not be read in this Pi session." }],
          details: undefined,
        };
      }
    },
  }));
}
