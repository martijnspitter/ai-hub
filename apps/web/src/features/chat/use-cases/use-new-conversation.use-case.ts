import {
	type ChangeEvent,
	type FormEvent,
	type KeyboardEvent,
	type SyntheticEvent,
	useEffect,
	useId,
} from "react";
import { contextOf } from "@/core/actions/action";
import { useInjected } from "@/core/di/use-injected";
import { useRequestStatusRepository } from "@/core/repositories/use-request-status.repository";
import { ActionServiceToken } from "@/core/services/action.service";
import { ViewScopeServiceToken } from "@/core/services/view-scope.service";
import { paths } from "@/shared/lib/paths";
import { useDraftRepository } from "../repositories/use-draft.repository";
import { usePeopleRepository } from "../repositories/use-people.repository";
import { ChatServiceToken } from "../services/chat.service";
import { handleQueryAt, parseHandles, suggest } from "../services/suggestions.mapper";
import type { Draft } from "../types/chat.types";

/** Start a direct conversation with people and/or agents, by handle, with autocomplete. */
export function useNewConversation() {
	const service = useInjected(ChatServiceToken);
	const people = usePeopleRepository();
	const scopes = useInjected(ViewScopeServiceToken);
	const actions = useInjected(ActionServiceToken);
	// The view scope, which keeps the typed handles, doubles as the id of the suggestions.
	const listboxId = useId();
	const { text, caret, active } = useDraftRepository(listboxId);
	const starting = useRequestStatusRepository(listboxId, "start") === "pending";

	useEffect(() => {
		void service.loadPeople();
		return () => void scopes.end(listboxId);
	}, [service, scopes, listboxId]);

	const query = handleQueryAt(text, caret);
	const suggestions = query ? suggest(people, query.prefix) : [];
	const activeIndex = Math.min(active, Math.max(suggestions.length - 1, 0));
	const handles = parseHandles(text);
	const change = (draft: Partial<Draft>) => void service.changeDraft(listboxId, draft);

	const pick = (handle: string) => {
		if (!query) {
			return;
		}
		const inserted = `@${handle} `;
		change({
			text: text.slice(0, query.start) + inserted + text.slice(caret),
			caret: query.start + inserted.length,
			active: 0,
		});
	};

	const start = async () => {
		if (handles.length === 0 || starting) {
			return;
		}
		const result = await scopes.track(listboxId, "start", () =>
			actions.request<string>("conversation.start", contextOf({ handles: handles.join(",") })),
		);
		if (result.ok) {
			change({ text: "" });
			void actions.runById("nav.open", contextOf({ path: paths.conversation(result.value) }));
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
			onChange: (event: ChangeEvent<HTMLInputElement>) =>
				change({
					text: event.target.value,
					caret: event.target.selectionStart ?? event.target.value.length,
					active: 0,
				}),
			onSelect: (event: SyntheticEvent<HTMLInputElement>) =>
				change({ caret: event.currentTarget.selectionStart ?? 0 }),
			onKeyDown: (event: KeyboardEvent<HTMLInputElement>) => {
				if (suggestions.length === 0) {
					return;
				}
				if (event.key === "ArrowDown" || event.key === "ArrowUp") {
					event.preventDefault();
					const step = event.key === "ArrowDown" ? 1 : suggestions.length - 1;
					change({ active: (activeIndex + step) % suggestions.length });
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
