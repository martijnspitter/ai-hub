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
import { useChatChannelsRepository } from "../repositories/use-chat-channels.repository";
import { useDraftRepository } from "../repositories/use-draft.repository";
import { channelPickerRows } from "../services/channel-picker.mapper";
import { ChatServiceToken } from "../services/chat.service";

/**
 * The "+" picker (#282): browse the channels you are not in and join one, or create the channel the search text names.
 * Joining and creating are the `channel.join` and `channel.create` actions; the channel then opens. `j`/`k` move
 * through the rows, `↓`/`↑` do from the search field, `enter` picks.
 */
export function useChannelPicker() {
	const service = useInjected(ChatServiceToken);
	const scopes = useInjected(ViewScopeServiceToken);
	const actions = useInjected(ActionServiceToken);
	const selection = useInjected(SelectionServiceToken);
	const scope = useId();
	const channels = useChatChannelsRepository();
	const { text } = useDraftRepository(scope);
	const working = useRequestStatusRepository(scope, "pick") === "pending";

	useEffect(() => {
		void service.loadChannels();
		return () => void scopes.end(scope);
	}, [service, scopes, scope]);

	const rows = channelPickerRows(channels, text);
	const list = useListSelection(
		scope,
		rows.map((row) => ({ id: row.id })),
	);
	const ids = rows.map((row) => row.id);

	const pick = async (id: string) => {
		const row = rows.find((candidate) => candidate.id === id);
		if (!row || working) {
			return;
		}
		const result = await scopes.track(scope, "pick", () =>
			actions.request<string>(
				row.kind === "create" ? "channel.create" : "channel.join",
				contextOf(row.kind === "create" ? { name: row.name } : { channel: row.name }),
			),
		);
		if (result.ok) {
			void actions.runById("picker.close", contextOf({}));
			void actions.runById("nav.open", contextOf({ path: paths.channel(result.value) }));
		}
	};

	return {
		viewModel: {
			title: translate("channels.picker.title"),
			description: translate("channels.picker.description"),
			query: text,
			rows,
			selectedId: list.selectedId,
			working,
			isEmpty: rows.length === 0,
			emptyText: translate(text.trim() === "" ? "channels.picker.none" : "channels.picker.empty"),
		},
		handlers: {
			onQueryChange: (event: ChangeEvent<HTMLInputElement>) =>
				void service.changeDraft(scope, { text: event.target.value }),
			...list.handlers,
			onPick: (id: string) => void pick(id),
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
						void pick(target.id);
					}
				}
			},
			onClose: () => void actions.runById("picker.close", contextOf({})),
		},
	};
}
