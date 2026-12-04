import { defineAction } from "@/core/actions/action";
import { CreateHandoffCommand } from "../commands/create-handoff.command";

/** `handoff.create` asks another person's agent to take on work: `agent` (its handle), `threadId`, `what`, `repo`. */
export const handoffActions = [
	defineAction({
		id: "handoff.create",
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
