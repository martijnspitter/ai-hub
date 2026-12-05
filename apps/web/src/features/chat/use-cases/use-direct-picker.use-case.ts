import { type ChangeEvent, type KeyboardEvent, useEffect, useId } from "react";
import { contextOf } from "@/core/actions/action";
import { useListSelection } from "@/core/actions/use-list-selection";
import { useInjected } from "@/core/di/use-injected";
import { translate } from "@/core/i18n/translate";
import { useRequestStatusRepository } from "@/core/repositories/use-request-status.repository";
import { ActionServiceToken } from "@/core/services/action.service";
import { SelectionServiceToken } from "@/core/services/selection.service";
import { ViewScopeServiceToken } from "@/core/services/view-scope.service";
import { paths } from "@/shared/lib/paths";
import { useChatMeRepository } from "../repositories/use-chat-me.repository";
import { useConversationsRepository } from "../repositories/use-conversations.repository";
import { useDraftRepository } from "../repositories/use-draft.repository";
import { usePeopleRepository } from "../repositories/use-people.repository";
import { ChatServiceToken } from "../services/chat.service";
import { pickerPeople } from "../services/people-picker.mapper";

/**
 * The "New" picker (#282): people and agents, searchable. Picking one starts the conversation with them, or continues
 * the one you already have (the hub answers with its id), and opens it with its earlier messages. `j`/`k` move through
 * the rows (the list actions), `↓`/`↑` do from the search field, `enter` picks.
 */
export function useDirectPicker() {
	const service = useInjected(ChatServiceToken);
	const scopes = useInjected(ViewScopeServiceToken);
	const actions = useInjected(ActionServiceToken);
	const selection = useInjected(SelectionServiceToken);
	const scope = useId();
	const me = useChatMeRepository();
	const people = usePeopleRepository();
	const { self } = useConversationsRepository();
	const { text } = useDraftRepository(scope);
	const starting = useRequestStatusRepository(scope, "start") === "pending";

	useEffect(() => {
		void service.loadPeople();
		return () => void scopes.end(scope);
	}, [service, scopes, scope]);

	const rows = pickerPeople(people, text, me?.user.id ?? null).map((person) => ({
		...person,
		id: person.handle,
	}));
	const list = useListSelection(
		scope,
		rows.map((row) => ({ id: row.id })),
	);
	const ids = rows.map((row) => row.id);

	const pick = async (handle: string) => {
		if (starting) {
			return;
		}
		const result = await scopes.track(scope, "start", () =>
			actions.request<string>("conversation.start", contextOf({ handles: handle })),
		);
		if (result.ok) {
			void actions.runById("picker.close", contextOf({}));
			void actions.runById(
				"nav.open",
				contextOf({
					path: result.value === self?.id ? paths.me : paths.conversation(result.value),
				}),
			);
		}
	};

	return {
		viewModel: {
			title: translate("chat.picker.title"),
			description: translate("chat.picker.description"),
			query: text,
			rows,
			selectedId: list.selectedId,
			starting,
			isEmpty: rows.length === 0,
		},
		handlers: {
			onQueryChange: (event: ChangeEvent<HTMLInputElement>) =>
				void service.changeDraft(scope, { text: event.target.value }),
			...list.handlers,
			onPick: (handle: string) => void pick(handle),
			onKeyDown: (event: KeyboardEvent<HTMLElement>) => {
				if (event.key === "ArrowDown" || event.key === "ArrowUp") {
					event.preventDefault();
					void selection.changeSelection(
						scope,
						event.key === "ArrowDown" ? "next" : "previous",
						ids,
					);
				} else if (event.key === "Enter") {
					const target = rows.find((row) => row.id === list.selectedId) ?? rows[0];
					if (target) {
						event.preventDefault();
						void pick(target.handle);
					}
				}
			},
			onClose: () => void actions.runById("picker.close", contextOf({})),
		},
	};
}
