import { useEffect, useId } from "react";
import { contextOf } from "@/core/actions/action";
import { useListSelection } from "@/core/actions/use-list-selection";
import { usePlace } from "@/core/actions/use-place";
import { useInjected } from "@/core/di/use-injected";
import { translate } from "@/core/i18n/translate";
import { useLoadStatusRepository } from "@/core/repositories/use-request-status.repository";
import { ActionServiceToken } from "@/core/services/action.service";
import { ViewScopeServiceToken } from "@/core/services/view-scope.service";
import {
	ChannelsServiceToken,
	useChannelsRepository,
	useThreadsRepository,
} from "@/features/channels";
import { useChatMeRepository, useConversationsRepository } from "@/features/direct-conversations";
import {
	inSendOrder,
	ScheduledMessagesServiceToken,
	scheduledCountLabel,
	useScheduleDraftRepository,
	useScheduledCancellationRepository,
	useScheduledMessagesRepository,
} from "@/features/scheduled-messages";
import { useNow } from "@/shared/lib/use-now";
import { toCancelDialog } from "../services/scheduled-cancel.mapper";
import { directLabelsOf, placeOf, unknownThreadIds } from "../services/scheduled-places.mapper";
import { toScheduledListRows, toScheduledRowViewModel } from "../services/scheduled-rows.mapper";
import type { ScheduledListViewModel } from "../types/scheduled-list.types";

/** How often the times ("in 25 min") are read again while the list is open. */
const CLOCK_TICK_MS = 30_000;

/**
 * Your scheduled messages (#309): your own pending messages, soonest first, and the ones that failed, each with where it
 * goes, a snippet, when it goes out (or why it did not) and its actions (edit, reschedule, send now, cancel). Rows are one
 * selectable list: `j`/`k`, and the selected row's own keys. Edit and reschedule open the time picker in this list's scope;
 * cancel asks first, because it erases the text.
 */
export function useScheduledList() {
	const service = useInjected(ScheduledMessagesServiceToken);
	const channelsService = useInjected(ChannelsServiceToken);
	const actions = useInjected(ActionServiceToken);
	const scopes = useInjected(ViewScopeServiceToken);
	const scope = useId();
	const { messages, loaded } = useScheduledMessagesRepository();
	const channels = useChannelsRepository();
	const threads = useThreadsRepository();
	const { conversations, actors } = useConversationsRepository();
	const me = useChatMeRepository();
	const load = useLoadStatusRepository(scope, "scheduled");
	const picking = useScheduleDraftRepository(scope);
	const cancelling = useScheduledCancellationRepository(scope);
	const now = useNow(messages.length > 0, CLOCK_TICK_MS);

	useEffect(() => {
		void scopes.track(scope, "scheduled", () => service.loadScheduled());
		return () => void scopes.end(scope);
	}, [service, scopes, scope]);

	// A reply names its thread: read the ones the store does not have yet (after a reload only the open thread is there).
	const missing = unknownThreadIds(messages, threads).join(",");
	useEffect(() => {
		for (const threadId of missing === "" ? [] : missing.split(",")) {
			void channelsService.loadThread(threadId);
		}
	}, [channelsService, missing]);

	const sources = {
		channels,
		directLabels: directLabelsOf(conversations, actors, me),
		threads,
	};
	const sorted = inSendOrder(messages);
	const places = Object.fromEntries(
		sorted.map((message) => [message.id, placeOf(message, sources)]),
	);
	const itemRows = toScheduledListRows(sorted, places, scope);
	usePlace("scheduled");
	const list = useListSelection(scope, itemRows);
	const dataOf = (id: string) => itemRows.find((row) => row.id === id)?.itemData ?? {};
	const drop = () => void actions.runById("scheduled.dropCancel", contextOf({ scope }));

	let state: ScheduledListViewModel["state"] = "ready";
	if (!loaded) {
		state = load === "failed" ? "failed" : "loading";
	} else if (sorted.length === 0) {
		state = "empty";
	}

	return {
		viewModel: {
			state,
			title: translate("scheduled.title"),
			count: sorted.length > 0 ? scheduledCountLabel(sorted.length) : "",
			rows: sorted.map((message) =>
				toScheduledRowViewModel(message, places[message.id] ?? { where: "", threadTitle: "" }, now),
			),
			selectedId: list.selectedId,
			pickerScope: scope,
			cancelDialog: toCancelDialog(cancelling),
		},
		handlers: {
			...list.handlers,
			onRetry: () => void scopes.track(scope, "scheduled", () => service.loadScheduled()),
			onEdit: (id: string) => void actions.runById("scheduled.edit", contextOf(dataOf(id))),
			onReschedule: (id: string) =>
				void actions.runById("scheduled.reschedule", contextOf(dataOf(id))),
			onSendNow: (id: string) => void actions.runById("scheduled.sendNow", contextOf(dataOf(id))),
			onCancel: (id: string) => void actions.runById("scheduled.askCancel", contextOf(dataOf(id))),
			onDropCancel: drop,
			onConfirmCancel: () => {
				if (!cancelling) {
					return;
				}
				drop();
				void actions.runById("scheduled.cancel", contextOf({ scheduledId: cancelling.id }));
			},
			// The picker's button: the new time, and for an edit the text, to the one action that changes a scheduled message.
			onConfirmPicker: (input: { sendAt: string; body: string }) =>
				actions.runById(
					"scheduled.update",
					contextOf({
						scheduledId: picking.scheduledId,
						version: String(picking.version),
						sendAt: input.sendAt,
						...(picking.mode === "edit" ? { body: input.body } : {}),
					}),
				),
		},
	};
}
