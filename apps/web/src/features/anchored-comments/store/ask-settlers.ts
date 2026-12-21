import type { Settler } from "@/core/middleware/settle.middleware";
import type { AskAgentAboutInput } from "../types/anchored-comments.types";
import { diffCommentSettled } from "./diff-comments.slice";

/** The hub answered `ask_agent_about` about a diff: the box closes, or shows what the hub refused. */
const settleAsk: Settler = (command, result) => {
	const { subject } = command.payload as AskAgentAboutInput;
	if (subject.kind !== "diff") {
		return null;
	}
	return diffCommentSettled({
		diffId: subject.diffId,
		failure: result.ok ? null : result.failure,
	});
};

/** The commands that settle something in the store, by type: pass to `defineFeature`. */
export const askSettlers: Readonly<Record<string, Settler>> = {
	ask_agent_about: settleAsk,
};
