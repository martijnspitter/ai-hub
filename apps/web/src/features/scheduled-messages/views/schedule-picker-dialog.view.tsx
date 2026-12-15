import { Dialog } from "@/shared/ui/dialog";
import {
	type SchedulePickerProps,
	useSchedulePicker,
} from "../use-cases/use-schedule-picker.use-case";
import { SchedulePickerView } from "./schedule-picker.view";

/**
 * The time picker in its dialog (#309); on a phone the usual sheet with the buttons under the fields. Closing it keeps
 * what was chosen until the view goes. The same for Send later (composer), edit and reschedule (the Scheduled list).
 */
export function SchedulePickerDialogView(props: SchedulePickerProps) {
	const { viewModel, handlers } = useSchedulePicker(props);
	const { picker, sheet } = viewModel;
	return (
		<Dialog
			open={viewModel.open}
			onOpenChange={handlers.onOpenChange}
			title={picker.title}
			description={picker.description}
			placement={sheet ? "sheet" : "center"}
			size="wide"
			closeLabel={viewModel.closeLabel}
		>
			{sheet && (
				<header className="flex flex-col gap-0.5 pr-14 pl-4">
					<h2 className="font-semibold text-base">{picker.title}</h2>
					<p className="text-ink-muted text-sm">{picker.description}</p>
				</header>
			)}
			{viewModel.open && (
				<SchedulePickerView
					picker={picker}
					handlers={handlers}
					idPrefix="schedule"
					narrow={sheet}
				/>
			)}
		</Dialog>
	);
}
