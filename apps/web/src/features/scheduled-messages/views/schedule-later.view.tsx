import { Button } from "@/shared/ui/button";
import { Icon } from "@/shared/ui/icon";
import { Tooltip } from "@/shared/ui/tooltip";
import type { ConfirmSchedule } from "../types/scheduled-message.types";
import {
	type ScheduleLaterProps,
	useScheduleLater,
} from "../use-cases/use-schedule-later.use-case";
import { SchedulePickerDialogView } from "./schedule-picker-dialog.view";

/**
 * "Send later" beside a composer's Send button, and its time picker (#309). Nothing while the web does not offer it.
 * `onConfirm` posts nothing itself: the composer, which knows its draft and its space, runs the action with the chosen time.
 */
export function ScheduleLaterView({
	onConfirm,
	...props
}: ScheduleLaterProps & {
	readonly onConfirm: ConfirmSchedule;
}) {
	const { viewModel, handlers } = useScheduleLater(props);
	if (!viewModel.available) {
		return null;
	}
	return (
		<>
			<Tooltip label={viewModel.hint}>
				<Button
					type="button"
					variant="ghost"
					disabled={!viewModel.enabled}
					onClick={handlers.onOpen}
				>
					<Icon name="waiting" />
					{viewModel.label}
				</Button>
			</Tooltip>
			<SchedulePickerDialogView scope={props.scope} onConfirm={onConfirm} />
		</>
	);
}
