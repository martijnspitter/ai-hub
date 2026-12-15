import { useEffect, useId } from "react";
import { contextOf } from "@/core/actions/action";
import { useListSelection } from "@/core/actions/use-list-selection";
import { usePlace } from "@/core/actions/use-place";
import { useInjected } from "@/core/di/use-injected";
import { translate } from "@/core/i18n/translate";
import { useLoadStatusRepository } from "@/core/repositories/use-request-status.repository";
import { ActionServiceToken } from "@/core/services/action.service";
import { ViewScopeServiceToken } from "@/core/services/view-scope.service";
import { useNow } from "@/shared/lib/use-now";
import { useScheduleDraftRepository } from "../repositories/use-schedule-draft.repository";
import { useScheduledMessagesRepository } from "../repositories/use-scheduled-messages.repository";
import { ScheduledMessagesServiceToken } from "../services/scheduled-messages.service";
import {
	inSendOrder,
	scheduledCountLabel,
	toScheduledListRows,
	toScheduledRowViewModel,
} from "../services/scheduled-rows.mapper";
import type { ScheduledListViewModel } from "../types/scheduled-message.types";

/** How often the times ("in 25 min") are read again while the list is open. */
const CLOCK_TICK_MS = 30_000;

/**
 * Your scheduled messages (#309): the author's pending messages, soonest first, each with where it goes, a snippet, when it
 * goes out and its actions (edit, reschedule, send now, cancel). Rows are one selectable list: `j`/`k`, and the selected row's
 * own keys. Edit and reschedule open the time picker in this list's scope.
 */
export function useScheduledList() {
	const service = useInjected(ScheduledMessagesServiceToken);
	const actions = useInjected(ActionServiceToken);
	const scopes = useInjected(ViewScopeServiceToken);
	const scope = useId();
	const { messages, loaded } = useScheduledMessagesRepository();
	const load = useLoadStatusRepository(scope, "scheduled");
	const picking = useScheduleDraftRepository(scope);
	const now = useNow(messages.length > 0, CLOCK_TICK_MS);

	useEffect(() => {
		void scopes.track(scope, "scheduled", () => service.loadScheduled());
		return () => void scopes.end(scope);
	}, [service, scopes, scope]);

	const sorted = inSendOrder(messages);
	const itemRows = toScheduledListRows(sorted, scope);
	usePlace("scheduled");
	const list = useListSelection(scope, itemRows);
	const dataOf = (id: string) => itemRows.find((row) => row.id === id)?.itemData ?? {};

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
			rows: sorted.map((message) => toScheduledRowViewModel(message, now)),
			selectedId: list.selectedId,
			pickerScope: scope,
		},
		handlers: {
			...list.handlers,
			onRetry: () => void scopes.track(scope, "scheduled", () => service.loadScheduled()),
			onEdit: (id: string) => void actions.runById("scheduled.edit", contextOf(dataOf(id))),
			onReschedule: (id: string) =>
				void actions.runById("scheduled.reschedule", contextOf(dataOf(id))),
			onSendNow: (id: string) => void actions.runById("scheduled.sendNow", contextOf(dataOf(id))),
			onCancel: (id: string) => void actions.runById("scheduled.cancel", contextOf(dataOf(id))),
			// The picker's button: the new time, and for an edit the text, to the one action that changes a scheduled message.
			onConfirmPicker: (input: { sendAt: string; body: string }) =>
				actions.runById(
					"scheduled.update",
					contextOf({
						scheduledId: picking.scheduledId,
						sendAt: input.sendAt,
						...(picking.mode === "edit" ? { body: input.body } : {}),
					}),
				),
		},
	};
}
