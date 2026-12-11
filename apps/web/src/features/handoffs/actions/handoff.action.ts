import { defineAction } from "@/core/actions/action";
import { OpenCommandViewCommand } from "@/core/commands/open-command-view.command";
import { ChangeHandoffDraftCommand } from "../commands/change-handoff-draft.command";
import { CreateHandoffCommand } from "../commands/create-handoff.command";

/**
 * A handoff asks another person's agent to take on work, in three steps (#449, the drill-down): `handoff.choose` opens
 * the command centre in the `handoff.agent` view of a channel's thread (the thread publishes `threadId` and
 * `threadInChannel`); its `↵` is `handoff.compose` (`agent`, its handle, and `threadId`), which opens the form, a
 * dialog, with the agent fixed; sending it is `handoff.create` (`agent`, `threadId`, `what`, `repo`).
 */
export const handoffActions = [
	defineAction({
		id: "handoff.choose",
		group: "thread",
		label: "actions.handoff.choose",
		where: "thread",
		command: ({ data }) =>
			data.threadId && data.threadInChannel === "true"
				? OpenCommandViewCommand({ view: "handoff.agent" })
				: null,
	}),
	defineAction({
		id: "handoff.compose",
		group: "thread",
		label: "actions.handoff.compose",
		where: "global",
		command: ({ data }) =>
			data.agent && data.threadId
				? ChangeHandoffDraftCommand({
						threadId: data.threadId,
						change: { open: true, agent: data.agent },
					})
				: null,
	}),
	defineAction({
		id: "handoff.create",
		group: "thread",
		label: "actions.handoff.create",
		where: "global",
		command: ({ data }) =>
			data.agent && data.threadId && data.what
				? CreateHandoffCommand({
						request: {
							agent: data.agent,
							threadId: data.threadId,
							what: data.what,
							repo: data.repo ?? "",
						},
					})
				: null,
	}),
];
