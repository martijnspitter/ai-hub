import { translate } from "@/core/i18n/translate";
import { useScheduledList } from "../use-cases/use-scheduled-list.use-case";
import { SchedulePickerDialogView } from "./schedule-picker-dialog.view";
import { ScheduledRowsView } from "./scheduled-rows.view";

/** The Scheduled page (#309): your messages the hub will post later, soonest first. Only you see them. */
export function ScheduledListView() {
	const { viewModel, handlers } = useScheduledList();
	return (
		<div className="flex max-w-3xl flex-col gap-4">
			<header className="flex flex-col gap-1">
				<h1 className="font-semibold text-2xl">{viewModel.title}</h1>
				<p className="text-ink-muted text-sm">
					{viewModel.count === ""
						? translate("scheduled.description")
						: translate("scheduled.descriptionCount", { count: viewModel.count })}
				</p>
			</header>
			<ScheduledRowsView
				list={{
					state: viewModel.state,
					rows: viewModel.rows,
					selectedId: viewModel.selectedId,
					count: viewModel.count,
				}}
				handlers={handlers}
				onRetry={handlers.onRetry}
			/>
			<SchedulePickerDialogView
				scope={viewModel.pickerScope}
				onConfirm={handlers.onConfirmPicker}
			/>
		</div>
	);
}
