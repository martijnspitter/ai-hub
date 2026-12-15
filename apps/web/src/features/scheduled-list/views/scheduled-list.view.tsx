import { translate } from "@/core/i18n/translate";
import { SchedulePickerDialogView } from "@/features/scheduled-messages";
import { Button } from "@/shared/ui/button";
import { Dialog } from "@/shared/ui/dialog";
import { useScheduledList } from "../use-cases/use-scheduled-list.use-case";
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
			<Dialog
				open={viewModel.cancelDialog.open}
				onOpenChange={(open) => {
					if (!open) {
						handlers.onDropCancel();
					}
				}}
				title={viewModel.cancelDialog.title}
				description={viewModel.cancelDialog.description}
				footer={
					<>
						<Button onClick={handlers.onDropCancel}>{translate("scheduled.cancel.keep")}</Button>
						<Button variant="primary" onClick={handlers.onConfirmCancel}>
							{translate("scheduled.cancel.confirm")}
						</Button>
					</>
				}
			/>
		</div>
	);
}
