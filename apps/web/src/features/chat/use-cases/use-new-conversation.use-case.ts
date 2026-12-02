import { useNavigate } from "@tanstack/react-router";
import {
	type ChangeEvent,
	type FormEvent,
	type KeyboardEvent,
	type SyntheticEvent,
	useEffect,
	useId,
	useState,
} from "react";
import { useInjected } from "@/core/di/use-injected";
import { usePeopleRepository } from "../repositories/use-people.repository";
import { ChatServiceToken } from "../services/chat.service";
import { suggest } from "./suggestions";

/** The handle being typed at the caret: the last word before it, with or without its @. */
function handleQueryAt(text: string, caret: number) {
	const match = /(^|[\s,])@?([a-z0-9._/-]*)$/i.exec(text.slice(0, caret));
	if (!match || match[2] === "") {
		return null;
	}
	const prefix = match[2] ?? "";
	return { start: caret - match[0].length + (match[1] ?? "").length, prefix };
}

/** Handles typed as `@anna bob/agent, carol`. */
export function parseHandles(text: string): string[] {
	return text
		.split(/[\s,]+/)
		.map((word) => word.replace(/^@/, ""))
		.filter((handle) => handle !== "");
}

/** Start a direct conversation with people and/or agents, by handle, with autocomplete. */
export function useNewConversation() {
	const service = useInjected(ChatServiceToken);
	const people = usePeopleRepository();
	const navigate = useNavigate();
	const [text, setText] = useState("");
	const [caret, setCaret] = useState(0);
	const [active, setActive] = useState(0);
	const [starting, setStarting] = useState(false);
	const listboxId = useId();

	useEffect(() => {
		void service.loadPeople();
	}, [service]);

	const query = handleQueryAt(text, caret);
	const suggestions = query ? suggest(people, query.prefix) : [];
	const activeIndex = Math.min(active, Math.max(suggestions.length - 1, 0));
	const handles = parseHandles(text);

	const pick = (handle: string) => {
		if (!query) {
			return;
		}
		const inserted = `@${handle} `;
		setText(text.slice(0, query.start) + inserted + text.slice(caret));
		setCaret(query.start + inserted.length);
		setActive(0);
	};

	const start = async () => {
		if (handles.length === 0 || starting) {
			return;
		}
		setStarting(true);
		const result = await service.startConversation(handles);
		setStarting(false);
		if (result.ok) {
			setText("");
			void navigate({
				to: "/direct/$conversationId",
				params: { conversationId: result.value },
			});
		}
	};

	return {
		viewModel: {
			text,
			starting,
			canStart: handles.length > 0 && !starting,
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
			onChange: (event: ChangeEvent<HTMLInputElement>) => {
				setText(event.target.value);
				setCaret(event.target.selectionStart ?? event.target.value.length);
				setActive(0);
			},
			onSelect: (event: SyntheticEvent<HTMLInputElement>) =>
				setCaret(event.currentTarget.selectionStart ?? 0),
			onKeyDown: (event: KeyboardEvent<HTMLInputElement>) => {
				if (suggestions.length === 0) {
					return;
				}
				if (event.key === "ArrowDown" || event.key === "ArrowUp") {
					event.preventDefault();
					const step = event.key === "ArrowDown" ? 1 : suggestions.length - 1;
					setActive((activeIndex + step) % suggestions.length);
				} else if (event.key === "Tab" || event.key === "Enter") {
					event.preventDefault();
					pick(suggestions[activeIndex]?.handle ?? "");
				}
			},
			onPick: pick,
			onSubmit: (event: FormEvent<HTMLFormElement>) => {
				event.preventDefault();
				void start();
			},
		},
	};
}
