import { contextOf } from "@/core/actions/action";
import { useInjected } from "@/core/di/use-injected";
import { ActionServiceToken } from "@/core/services/action.service";
import { type SendTarget, toSendContext } from "@/features/composer";
import { usePendingMessagesRepository } from "../repositories/use-pending-messages.repository";
import { toPendingMessageViewModel } from "../services/message.mapper";

/**
 * The messages on their way in one thread of a space (`threadId` null: those starting a thread), and what a refused one
 * offers: try again, or discard it.
 */
export function usePendingSends(
	spaceId: string | null,
	threadId: string | null,
	target: SendTarget | null,
	meId: string | null,
) {
	const actions = useInjected(ActionServiceToken);
	const pending = usePendingMessagesRepository(spaceId);

	const retrySend = (clientId: string) => {
		const message = pending.find((candidate) => candidate.clientId === clientId);
		if (message) {
			void actions.runById(
				"message.send",
				contextOf(
					toSendContext({
						kind: target?.kind === "channel" ? "channel" : "direct",
						spaceId: message.spaceId,
						threadId: message.threadId,
						body: message.body,
						author: message.author,
						...(message.repo ? { repo: message.repo } : {}),
						...(message.addressed ? { addressed: message.addressed } : {}),
						clientId,
					}),
				),
			);
		}
	};

	return {
		viewModel: {
			pending: pending
				.filter((message) => message.threadId === threadId)
				.map((message) => toPendingMessageViewModel(message, meId)),
		},
		handlers: {
			onRetrySend: retrySend,
			onDiscard: (clientId: string) =>
				void actions.runById("message.discard", contextOf({ clientId })),
		},
	};
}
