import type { ConfirmSchedule } from "../types/scheduled-message.types";
import {
	type ScheduleLaterProps,
	useScheduleLater,
} from "../use-cases/use-schedule-later.use-case";
import { SchedulePickerDialogView } from "./schedule-picker-dialog.view";

/**
 * The time picker of Send later (#309) and the key that opens it (`⌘⇧Enter`); it draws no button: the composer's split
 * Send button has "Send later…" in its menu (#787).
 * `onConfirm` posts nothing itself: the composer, which knows its draft and its space, runs the action with the chosen time.
 */
export function ScheduleLaterView({
	onConfirm,
	...props
}: ScheduleLaterProps & {
	readonly onConfirm: ConfirmSchedule;
}) {
	useScheduleLater(props);
	return <SchedulePickerDialogView scope={props.scope} onConfirm={onConfirm} />;
}
