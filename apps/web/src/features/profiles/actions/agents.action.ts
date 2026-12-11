import { defineAction } from "@/core/actions/action";
import { NavigateCommand } from "@/core/commands/navigate.command";

/**
 * The agents directory (#232). `agents.filter` narrows it: the context's `path` is `/agents` with `?expertise=` and
 * `?repo=` (what the filter form's submit runs). `agents.panelClose` closes an agent's summary (`Esc`) while one is
 * open: the directory publishes `closePath` then.
 */
export const agentsActions = [
	defineAction({
		id: "agents.filter",
		group: "agent",
		label: "actions.agents.filter",
		where: "global",
		command: ({ data }) => (data.path ? NavigateCommand({ path: data.path }) : null),
	}),
	defineAction({
		id: "agents.panelClose",
		group: "agent",
		label: "actions.agents.panelClose",
		where: "agent-panel",
		keybinding: "escape",
		command: ({ data }) => (data.closePath ? NavigateCommand({ path: data.closePath }) : null),
	}),
];
