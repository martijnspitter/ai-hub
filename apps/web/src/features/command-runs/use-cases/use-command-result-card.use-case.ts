import { useMemo } from "react";
import { contextOf } from "@/core/actions/action";
import { useInjected } from "@/core/di/use-injected";
import { useActionContextRepository } from "@/core/repositories/use-action-context.repository";
import { useLayoutRepository } from "@/core/repositories/use-layout.repository";
import { ActionServiceToken } from "@/core/services/action.service";
import { useInvocationsRepository } from "@/features/extensions";
import {
	useMessageRepository,
	useThreadMessagesRepository,
} from "../repositories/use-command-runs.repository";
import { quoteOf, runAgainData, toResultCardOf } from "../services/runs.mapper";

/**
 * A message's command result card (#752): the frame, the sections in their layout (stacked on a phone), and superseded once
 * the thread holds a newer run of the same command and arguments. All of it from the event stream: a replaced result, the
 * run's end and a newer run change the card without a read. Its actions: Run again, Copy as Markdown, and Reply to a finding
 * or a hunk (quoted in the composer on screen).
 */
export function useCommandResultCard(messageId: string) {
	const message = useMessageRepository(messageId);
	const threadId = message?.threadId ?? "";
	const messages = useThreadMessagesRepository(threadId);
	const invocations = useInvocationsRepository();
	const { narrow } = useLayoutRepository();
	const actions = useInjected(ActionServiceToken);
	const published = useActionContextRepository();
	const card = useMemo(
		() => toResultCardOf(message, { messages, invocations, narrow }),
		[message, messages, invocations, narrow],
	);
	return {
		viewModel: { card },
		handlers: {
			onRunAgain: () => {
				if (card) {
					void actions.runById("extensions.run", contextOf(runAgainData(card.run, threadId)));
				}
			},
			onCopy: async (markdown: string) => {
				const result = await actions.runById("commandResult.copy", contextOf({ markdown }));
				return result?.ok === true && result.value === true;
			},
			onReply: (quote: string) =>
				void actions.runById("composer.quote", {
					contexts: published.contexts,
					data: { ...published.data, quote: quoteOf(quote) },
				}),
		},
	};
}
