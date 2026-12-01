import {
	type ChangeEvent,
	type FormEvent,
	type KeyboardEvent,
	type SyntheticEvent,
	useEffect,
	useId,
	useLayoutEffect,
	useRef,
	useState,
} from "react";
import { useInjected } from "@/core/di/use-injected";
import { InboxServiceToken, useUnreadRepository } from "@/features/inbox";
import { completeMention, mentionQueryAt } from "@/shared/lib/mentions";
import { useChatMeRepository } from "../repositories/use-chat-me.repository";
import { usePeopleRepository } from "../repositories/use-people.repository";
import { ChatServiceToken, type SendTarget } from "../services/chat.service";
import { suggest } from "./suggestions";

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
	const me = useChatMeRepository();
	const people = usePeopleRepository();
	const unread = useUnreadRepository();
	const [text, setText] = useState("");
	const [caret, setCaret] = useState(0);
	const [active, setActive] = useState(0);
	const [dismissedAt, setDismissedAt] = useState<number | null>(null);
	const inputRef = useRef<HTMLTextAreaElement>(null);
	// Where to put the caret once a completed mention has rendered (before the next key reaches the input).
	const caretAfterRender = useRef<number | null>(null);
	const listboxId = useId();

	useEffect(() => {
		void service.loadPeople();
	}, [service]);

	useLayoutEffect(() => {
		const at = caretAfterRender.current;
		if (at !== null && inputRef.current?.value === text) {
			caretAfterRender.current = null;
			inputRef.current.setSelectionRange(at, at);
		}
	}, [text]);

	const query = mentionQueryAt(text, caret);
	const suggestions = query && query.start !== dismissedAt ? suggest(people, query.prefix) : [];
	const activeIndex = Math.min(active, Math.max(suggestions.length - 1, 0));

	const pick = (handle: string) => {
		if (!query) {
			return;
		}
		const next = completeMention(text, query, caret, handle);
		setText(next.text);
		setCaret(next.caret);
		setActive(0);
		caretAfterRender.current = next.caret;
		inputRef.current?.focus();
	};

	const send = () => {
		const body = text;
		if (!target || !me || body.trim() === "") {
			return;
		}
		setText("");
		setCaret(0);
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
					setActive((activeIndex + 1) % suggestions.length);
					break;
				case "ArrowUp":
					setActive((activeIndex + suggestions.length - 1) % suggestions.length);
					break;
				case "Enter":
				case "Tab":
					pick(suggestions[activeIndex]?.handle ?? "");
					break;
				case "Escape":
					setDismissedAt(query?.start ?? null);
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

	const track = (event: SyntheticEvent<HTMLTextAreaElement>) =>
		setCaret(event.currentTarget.selectionStart);

	return {
		viewModel: {
			text,
			label,
			disabled: target === null,
			canSend: target !== null && text.trim() !== "",
			inputRef,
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
			onChange: (event: ChangeEvent<HTMLTextAreaElement>) => {
				setText(event.target.value);
				setCaret(event.target.selectionStart);
				setActive(0);
			},
			onSelect: track,
			onKeyDown,
			onPick: pick,
			onSubmit: (event: FormEvent<HTMLFormElement>) => {
				event.preventDefault();
				send();
			},
		},
	};
}
