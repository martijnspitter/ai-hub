import { markdownEditorLabels } from "@/core/i18n/markdown-editor-labels";
import { translate } from "@/core/i18n/translate";
import { cx } from "@/shared/lib/cx";
import { Button } from "@/shared/ui/button";
import { Input } from "@/shared/ui/input";
import { MarkdownEditor } from "@/shared/ui/markdown-editor";
import type {
	SchedulePickerHandlers,
	SchedulePickerViewModel,
} from "../types/scheduled-message.types";

// On a phone every control is at least 44px tall and text fields are 16px (docs/design/04 §10a).
const tall = "min-h-11 text-base";
const noSubmit = () => undefined;

/**
 * The time picker of Send later, edit and reschedule (#309), as the dialog draws it: quick choices, "At…" with a date
 * and a time, the chosen time in words and the viewer's time zone, what is wrong in words, and the buttons. When editing
 * it starts with the message's text. `idPrefix` keeps the ids of two copies on one page (the workshop) apart.
 */
export function SchedulePickerView({
	picker,
	handlers,
	idPrefix,
	narrow = false,
	state,
}: {
	picker: SchedulePickerViewModel;
	handlers: SchedulePickerHandlers;
	idPrefix: string;
	narrow?: boolean;
	/** The workshop's name of the state this copy is drawn in. */
	state?: string;
}) {
	const bodyId = `${idPrefix}-body`;
	const bodyLabelId = `${bodyId}-label`;
	const bodyErrorId = `${bodyId}-error`;
	const errorId = `${idPrefix}-error`;
	return (
		<form
			aria-label={picker.title}
			data-state={state}
			onSubmit={handlers.onSubmit}
			className={cx("flex min-h-0 flex-col gap-4", narrow && "flex-1 px-4 pb-4")}
		>
			{picker.showBody && (
				<div className="flex flex-col gap-1 text-sm">
					<span id={bodyLabelId} className="font-medium">
						{translate("scheduled.picker.body")}
					</span>
					{/* `↵` is a line and `⌘↵` does nothing, as in the textarea before: the button schedules. */}
					<MarkdownEditor
						value={picker.body}
						onChange={handlers.onBodyChange}
						onSubmit={noSubmit}
						enter="newline"
						label={translate("scheduled.picker.body")}
						labels={markdownEditorLabels()}
						toolbar
						// A dialog opens with the text to edit under the caret; the workshop's copies leave the page's focus alone.
						autoFocus={state === undefined}
						minLines={4}
						aria={{
							"aria-labelledby": bodyLabelId,
							"aria-invalid": picker.bodyError !== "",
							"aria-describedby": picker.bodyError !== "" ? bodyErrorId : undefined,
						}}
					/>
					{picker.bodyError !== "" && (
						<span id={bodyErrorId} role="alert" className="text-danger text-xs">
							{picker.bodyError}
						</span>
					)}
				</div>
			)}
			<fieldset className="flex min-w-0 flex-col gap-2 border-0 p-0">
				<legend className="pb-1 font-medium text-sm">{translate("scheduled.picker.when")}</legend>
				<div className="grid gap-2 sm:grid-cols-2">
					{picker.choices.map((choice) => (
						<button
							key={choice.id}
							type="button"
							aria-pressed={choice.selected}
							onClick={() => handlers.onChoose(choice.id)}
							className={cx(
								"flex flex-col items-start rounded-control border px-3 py-2 text-left text-sm outline-none transition-colors",
								"focus-visible:outline-2 focus-visible:outline-focus focus-visible:-outline-offset-1",
								choice.selected
									? "border-accent bg-accent-soft text-ink"
									: "border-line bg-surface text-ink hover:bg-hover",
								narrow && "min-h-11",
							)}
						>
							<span className="font-medium">{choice.label}</span>
							{choice.when !== "" && <span className="text-ink-muted text-xs">{choice.when}</span>}
						</button>
					))}
				</div>
				{picker.customSelected && (
					<div className="flex flex-wrap gap-3">
						<label className="flex min-w-0 flex-1 flex-col gap-1 text-sm">
							<span className="font-medium">{translate("scheduled.picker.date")}</span>
							<Input
								type="date"
								value={picker.date}
								aria-invalid={picker.error !== ""}
								aria-describedby={picker.error !== "" ? errorId : undefined}
								onChange={(event) => handlers.onDateChange(event.target.value)}
								className={cx(narrow && tall)}
							/>
						</label>
						<label className="flex min-w-0 flex-1 flex-col gap-1 text-sm">
							<span className="font-medium">{translate("scheduled.picker.time")}</span>
							<Input
								type="time"
								value={picker.time}
								aria-invalid={picker.error !== ""}
								aria-describedby={picker.error !== "" ? errorId : undefined}
								onChange={(event) => handlers.onTimeChange(event.target.value)}
								className={cx(narrow && tall)}
							/>
						</label>
					</div>
				)}
			</fieldset>
			<div className="flex flex-col gap-0.5 text-sm">
				{picker.error !== "" ? (
					<p id={errorId} role="alert" className="text-danger">
						{picker.error}
					</p>
				) : (
					picker.preview !== "" && (
						<p role="status" data-testid="schedule-preview" className="font-medium">
							{picker.preview}
						</p>
					)
				)}
				<p className="text-ink-muted text-xs">{picker.zone}</p>
			</div>
			<div className={cx("flex gap-2", narrow ? "flex-col-reverse" : "items-center justify-end")}>
				<Button onClick={handlers.onCancel} className={cx(narrow && tall)}>
					{translate("scheduled.picker.cancel")}
				</Button>
				<Button
					type="submit"
					variant="primary"
					disabled={picker.sending}
					className={cx(narrow && tall)}
				>
					{picker.sending ? translate("scheduled.picker.sending") : picker.submitLabel}
				</Button>
			</div>
		</form>
	);
}
