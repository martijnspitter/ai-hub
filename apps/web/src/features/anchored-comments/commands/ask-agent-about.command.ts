import { type CommandHandler, defineCommand, idempotencyKeyOf } from "@/core/commands/command";
import type { IAnchoredCommentsAdapter } from "../adapters/anchored-comments.adapter";
import { diffCommentSending } from "../store/diff-comments.slice";
import type { AskAgentAboutInput } from "../types/anchored-comments.types";

/**
 * operationId `ask_agent_about`: talk about a line of a diff or a message, in its thread, with your own agent
 * (`to: "me"`) or as a plain comment (`to: "nobody"`). Resolves to the id of the message it posted; the message itself
 * arrives as `message.posted`. For a diff the box shows "Sending…" at once (the one optimistic dispatch), and a settler
 * closes it or shows the hub's refusal.
 */
export const AskAgentAboutCommand = defineCommand<AskAgentAboutInput, string>(
	"ask_agent_about",
	"remote",
);

export function createAskAgentAboutHandler(
	adapter: IAnchoredCommentsAdapter,
): CommandHandler<ReturnType<typeof AskAgentAboutCommand>> {
	return (command, { dispatch }) => {
		const { subject } = command.payload;
		if (subject.kind === "diff") {
			dispatch(diffCommentSending({ diffId: subject.diffId }));
		}
		return adapter.askAgentAbout(command.payload, idempotencyKeyOf(command));
	};
}
