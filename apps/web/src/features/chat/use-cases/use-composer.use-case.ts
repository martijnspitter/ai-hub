import {
	type ChangeEvent,
	type FormEvent,
	type KeyboardEvent,
	type SyntheticEvent,
	useEffect,
	useId,
} from "react";
import { useInjected } from "@/core/di/use-injected";
import { ViewScopeServiceToken } from "@/core/services/view-scope.service";
import { InboxServiceToken, useUnreadRepository } from "@/features/inbox";
import { completeMention, mentionQueryAt } from "@/shared/lib/mentions";
import { useChatMeRepository } from "../repositories/use-chat-me.repository";
import { useDraftRepository } from "../repositories/use-draft.repository";
import { usePeopleRepository } from "../repositories/use-people.repository";
import { ChatServiceToken, type SendTarget } from "../services/chat.service";
import { suggest } from "../services/suggestions.mapper";
import type { Draft } from "../types/chat.types";

export interface ComposerProps {
	/** Where the message goes; null while the space is still loading. */
	readonly target: SendTarget | null;
	/** The space's id, to mark its inbox items done when you answer; null before it exists. */
	readonly spaceId: string | null;
	/** Reply in this thread; null starts a new one. */
	readonly threadId: string | null;
	readonly label: string;
}

/**
 * The always-visible composer: `enter` sends, `shift+enter` adds a line, `@` suggests people and agents. Sending
 * marks the space's inbox items done: you've answered.
 */
export function useComposer({ target, spaceId, threadId, label }: ComposerProps) {
	const service = useInjected(ChatServiceToken);
	const inbox = useInjected(InboxServiceToken);
	const scopes = useInjected(ViewScopeServiceToken);
	const me = useChatMeRepository();
	const people = usePeopleRepository();
	const unread = useUnreadRepository();
	// The composer's view scope, which keeps its draft, doubles as the id of its suggestions.
	const listboxId = useId();
	const { text, caret, active, dismissedAt, caretAfterRender } = useDraftRepository(listboxId);

	useEffect(() => {
		void service.loadPeople();
		return () => void scopes.end(listboxId);
	}, [service, scopes, listboxId]);

	const query = mentionQueryAt(text, caret);
	const suggestions = query && query.start !== dismissedAt ? suggest(people, query.prefix) : [];
	const activeIndex = Math.min(active, Math.max(suggestions.length - 1, 0));
	const change = (draft: Partial<Draft>) => void service.changeDraft(listboxId, draft);

	const pick = (handle: string) => {
		if (!query) {
			return;
		}
		const next = completeMention(text, query, caret, handle);
		change({ text: next.text, caret: next.caret, active: 0, caretAfterRender: next.caret });
	};

	const send = () => {
		const body = text;
		if (!target || !me || body.trim() === "") {
			return;
		}
		change({ text: "", caret: 0 });
		const seen = spaceId ? (unread[spaceId] ?? []) : [];
		if (seen.length > 0) {
			void inbox.complete(seen);
		}
		void service.send({ target, threadId, body, author: me.actor });
	};

	const onKeyDown = (event: KeyboardEvent<HTMLTextAreaElement>) => {
		if (event.nativeEvent.isComposing) {
			return;
		}
		if (suggestions.length > 0) {
			switch (event.key) {
				case "ArrowDown":
					change({ active: (activeIndex + 1) % suggestions.length });
					break;
				case "ArrowUp":
					change({ active: (activeIndex + suggestions.length - 1) % suggestions.length });
					break;
				case "Enter":
				case "Tab":
					pick(suggestions[activeIndex]?.handle ?? "");
					break;
				case "Escape":
					change({ dismissedAt: query?.start ?? null });
					break;
				default:
					return;
			}
			event.preventDefault();
			return;
		}
		if (event.key === "Enter" && !event.shiftKey) {
			event.preventDefault();
			send();
		}
	};

	return {
		viewModel: {
			text,
			label,
			disabled: target === null,
			canSend: target !== null && text.trim() !== "",
			caretAfterRender,
			listboxId,
			suggestions: suggestions.map((suggestion, index) => ({
				id: `${listboxId}-${index}`,
				handle: suggestion.handle,
				label: suggestion.label,
				active: index === activeIndex,
			})),
			activeId: suggestions.length > 0 ? `${listboxId}-${activeIndex}` : undefined,
		},
		handlers: {
			onChange: (event: ChangeEvent<HTMLTextAreaElement>) =>
				change({ text: event.target.value, caret: event.target.selectionStart, active: 0 }),
			onSelect: (event: SyntheticEvent<HTMLTextAreaElement>) =>
				change({ caret: event.currentTarget.selectionStart }),
			onKeyDown,
			onPick: pick,
			onSubmit: (event: FormEvent<HTMLFormElement>) => {
				event.preventDefault();
				send();
			},
		},
	};
}
