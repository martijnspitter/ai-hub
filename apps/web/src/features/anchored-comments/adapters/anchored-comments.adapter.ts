import { type HubApiClient, unwrap } from "@/core/adapters/hub-api.adapter";
import { createToken } from "@/core/di/container";
import type { components } from "@/shared/api/schema.gen";
import type { AskAgentAboutInput, AskSubject } from "../types/anchored-comments.types";

type ApiSubject = components["schemas"]["AskSubject"];

export interface IAnchoredCommentsAdapter {
	/** Posts a question or a comment about a subject (`ask_agent_about`); resolves to the new message's id. */
	askAgentAbout(input: AskAgentAboutInput, key: string): Promise<string>;
}

export const AnchoredCommentsAdapterToken =
	createToken<IAnchoredCommentsAdapter>("AnchoredCommentsAdapter");

export function toApiSubject(subject: AskSubject): ApiSubject {
	if (subject.kind === "message") {
		return { kind: "message", message_id: subject.messageId };
	}
	return {
		kind: "diff",
		diff_id: subject.diffId,
		path: subject.path,
		...(subject.hunk !== undefined ? { hunk: subject.hunk } : {}),
		...(subject.side !== undefined ? { side: subject.side } : {}),
		...(subject.line !== undefined ? { line: subject.line } : {}),
		...(subject.endLine !== undefined ? { end_line: subject.endLine } : {}),
	};
}

export function createAnchoredCommentsAdapter(client: HubApiClient): IAnchoredCommentsAdapter {
	return {
		async askAgentAbout(input, key) {
			const message = await unwrap(
				client.POST("/ask-agent-about", {
					params: { header: { "Idempotency-Key": key } },
					body: {
						subject: toApiSubject(input.subject),
						...(input.body === "" ? {} : { body: input.body }),
						// Absent is your own agent, `null` a plain comment: the hub tells them apart.
						...(input.to === "nobody" ? { to: null } : {}),
						...(input.threadId ? { thread_id: input.threadId } : {}),
					},
				}),
			);
			return message.id;
		},
	};
}
