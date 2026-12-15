import type { ReactNode } from "react";
import { translate } from "@/core/i18n/translate";
import { type ScheduledRowHandlers, ScheduledRowsView } from "@/features/scheduled-list";
import {
	ScheduledLineBodyView,
	type SchedulePickerHandlers,
	SchedulePickerView,
	type SchedulePickerViewModel,
} from "@/features/scheduled-messages";
import { cx } from "@/shared/lib/cx";
import { IconButton } from "@/shared/ui/icon-button";
import { useScheduledMessagesSpecimens } from "../use-cases/use-scheduled-messages-specimens.use-case";

/** What the specimens' controls do: nothing, and a submit that doesn't reload the workshop. */
const noPickerHandlers: SchedulePickerHandlers = {
	onChoose: () => undefined,
	onDateChange: () => undefined,
	onTimeChange: () => undefined,
	onBodyChange: () => undefined,
	onSubmit: (event) => event.preventDefault(),
	onCancel: () => undefined,
};
const noRowHandlers: ScheduledRowHandlers = {
	onEdit: () => undefined,
	onReschedule: () => undefined,
	onSendNow: () => undefined,
	onCancel: () => undefined,
	onSelect: () => undefined,
};

/** A specimen with its caption, in a hairline frame. */
function Frame({
	caption,
	part,
	className,
	children,
}: {
	caption: string;
	part: string;
	className?: string;
	children: ReactNode;
}) {
	return (
		<div data-frame={part} className="flex min-w-0 flex-col gap-1.5">
			<p className="font-medium text-ink-muted text-xs">{caption}</p>
			<div className={className ?? "overflow-clip rounded-panel border border-line"}>
				{children}
			</div>
		</div>
	);
}

function Heading({
	picker,
	closable = false,
}: {
	picker: SchedulePickerViewModel;
	closable?: boolean;
}) {
	return (
		<header className="flex items-start justify-between gap-2">
			<div className="flex min-w-0 flex-col gap-0.5">
				<h5 className="font-semibold text-base">{picker.title}</h5>
				<p className="text-ink-muted text-sm">{picker.description}</p>
			</div>
			{closable && <IconButton icon="close" label={translate("scheduled.picker.close")} />}
		</header>
	);
}

/** The dialog's popup as `shared/ui/dialog.tsx` draws it (wide), in the page instead of over it. */
function DialogPickerView({
	picker,
	idPrefix,
	state,
}: {
	picker: SchedulePickerViewModel;
	idPrefix: string;
	state: string;
}) {
	return (
		<section
			aria-label={picker.title}
			data-place="dialog"
			className="flex w-full max-w-xl flex-col gap-3 rounded-overlay border border-line bg-surface p-5 text-ink shadow-overlay"
		>
			<Heading picker={picker} />
			<SchedulePickerView
				picker={picker}
				handlers={noPickerHandlers}
				idPrefix={idPrefix}
				state={state}
			/>
		</section>
	);
}

/** On a phone: the bottom sheet (78% high, grabber), the buttons under the fields. */
function SheetPickerView({ picker }: { picker: SchedulePickerViewModel }) {
	return (
		<div className="relative h-[40rem] w-[24.375rem] bg-surface">
			<div aria-hidden="true" className="absolute inset-0 bg-scrim" />
			<section
				aria-label={picker.title}
				data-place="sheet"
				className="absolute inset-x-0 bottom-0 flex max-h-[90%] flex-col gap-3 rounded-t-overlay border-line border-t bg-panel text-ink shadow-overlay"
			>
				<div data-grabber className="flex h-11 shrink-0 items-center justify-center">
					<span aria-hidden="true" className="h-1 w-10 rounded-full bg-line" />
				</div>
				<div className="px-4">
					<Heading picker={picker} closable />
				</div>
				<SchedulePickerView
					picker={picker}
					handlers={noPickerHandlers}
					idPrefix="schedule-phone"
					narrow
				/>
			</section>
		</div>
	);
}

/**
 * Send later (#309), in the workshop: the time picker (dialog and phone sheet) in each of its states, the Scheduled
 * list in each of its states, and the line under a composer. Drawn from the live views with sample data.
 */
export function ScheduledMessagesSpecimensView() {
	const { viewModel } = useScheduledMessagesSpecimens();
	return (
		<section
			id="workshop-scheduled"
			aria-labelledby="ws-scheduled"
			data-specimen="ws-scheduled"
			className="flex flex-col gap-8"
		>
			<header className="flex flex-col gap-0.5 border-line border-b pb-1">
				<h2 id="ws-scheduled" className="font-semibold text-lg">
					{viewModel.title}
				</h2>
				<p className="max-w-5xl text-ink-muted text-sm">{viewModel.description}</p>
			</header>
			<section
				aria-label={translate("scheduled.specimens.picker")}
				data-specimen-part="picker"
				className="flex flex-col gap-4"
			>
				<div className="flex flex-col gap-1">
					<h3 className="font-semibold text-base">{translate("scheduled.specimens.picker")}</h3>
					<p className="max-w-5xl text-ink-muted text-sm">
						{translate("scheduled.specimens.picker.description")}
					</p>
				</div>
				<div className="grid max-w-5xl items-start gap-4 lg:grid-cols-2">
					{viewModel.pickers.map((specimen) => (
						<Frame key={specimen.key} caption={specimen.caption} part={specimen.key}>
							<div className="flex justify-center bg-surface-sunken p-4">
								<DialogPickerView
									picker={specimen.picker}
									idPrefix={`schedule-${specimen.key}`}
									state={specimen.key}
								/>
							</div>
						</Frame>
					))}
					<Frame
						caption={translate("scheduled.specimens.picker.phone")}
						part="phone"
						className="w-fit overflow-clip rounded-panel border border-line"
					>
						<SheetPickerView picker={viewModel.phone} />
					</Frame>
				</div>
			</section>
			<section
				aria-label={translate("scheduled.specimens.list")}
				data-specimen-part="list"
				className="flex flex-col gap-4"
			>
				<div className="flex flex-col gap-1">
					<h3 className="font-semibold text-base">{translate("scheduled.specimens.list")}</h3>
					<p className="max-w-5xl text-ink-muted text-sm">
						{translate("scheduled.specimens.list.description")}
					</p>
				</div>
				<div className="grid max-w-5xl items-start gap-4 lg:grid-cols-2">
					{viewModel.lists.map((specimen) => (
						<Frame
							key={specimen.key}
							caption={specimen.caption}
							part={specimen.key}
							className={cx(
								"overflow-clip rounded-panel border border-line p-4",
								specimen.key === "ready" && "lg:col-span-2",
							)}
						>
							<ScheduledRowsView
								list={specimen.list}
								handlers={noRowHandlers}
								onRetry={() => undefined}
							/>
						</Frame>
					))}
				</div>
			</section>
			<section
				aria-label={translate("scheduled.specimens.line")}
				data-specimen-part="line"
				className="flex max-w-5xl flex-col gap-4"
			>
				<div className="flex flex-col gap-1">
					<h3 className="font-semibold text-base">{translate("scheduled.specimens.line")}</h3>
					<p className="text-ink-muted text-sm">
						{translate("scheduled.specimens.line.description")}
					</p>
				</div>
				<Frame caption={translate("scheduled.specimens.line")} part="line">
					<div className="flex p-4">
						<ScheduledLineBodyView
							label={viewModel.line.label}
							next={viewModel.line.next}
							linkLabel={viewModel.line.link}
						/>
					</div>
				</Frame>
			</section>
		</section>
	);
}
