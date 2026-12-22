import { translate } from "@/core/i18n/translate";
import {
	NewThreadButtonView,
	NewThreadFormView,
	type NewThreadFormViewModel,
	type NewThreadHandlers,
} from "@/features/new-thread";
import { cx } from "@/shared/lib/cx";
import { IconButton } from "@/shared/ui/icon-button";
import type { ChannelSample } from "../types/new-thread-specimens.types";
import { ChannelHeaderView, ChannelThreadsView } from "./new-thread-channel.view";

/** What the specimens' controls do: nothing, and a submit that doesn't reload the workshop. */
const noHandlers: NewThreadHandlers = {
	onTitleChange: () => undefined,
	onMessageChange: () => undefined,
	onModeChange: () => undefined,
	onCommandChange: () => undefined,
	onArgumentChange: () => undefined,
	onChooseRepo: () => undefined,
	onResetRepo: () => undefined,
	onToggleAgent: () => undefined,
	onSend: () => undefined,
	onSubmit: (event) => event.preventDefault(),
	onKeyDown: () => undefined,
	onCancel: () => undefined,
};

interface SpecimenProps {
	form: NewThreadFormViewModel;
	channel: ChannelSample;
	/** Makes the ids of this copy of the form unique on the page. */
	idPrefix: string;
	/** The workshop's name of the state the form is drawn in. */
	state?: string;
}

function Heading({ channel, closable = false }: { channel: string; closable?: boolean }) {
	return (
		<header className="flex items-start justify-between gap-2">
			<div className="flex min-w-0 flex-col gap-0.5">
				<h5 className="font-semibold text-base">{translate("newThread.title")}</h5>
				<p className="text-ink-muted text-sm">{translate("newThread.titleIn", { channel })}</p>
			</div>
			{closable && <IconButton icon="close" label={translate("newThread.close")} />}
		</header>
	);
}

/** The dialog's popup as `shared/ui/dialog.tsx` draws it (wide), in the page instead of over it. */
export function DialogFormView({ form, channel, idPrefix, state }: SpecimenProps) {
	return (
		<section
			aria-label={translate("newThread.title")}
			data-place="dialog"
			className="flex w-full max-w-xl flex-col gap-3 rounded-overlay border border-line bg-surface p-5 text-ink shadow-overlay"
		>
			<Heading channel={channel.name} />
			<NewThreadFormView
				form={form}
				channel={channel.name}
				idPrefix={idPrefix}
				handlers={noHandlers}
				{...(state ? { state } : {})}
			/>
		</section>
	);
}

/** On a phone: the bottom sheet (78% high, grabber), the footer pinned under the fields that scroll. */
function SheetFormView({ form, channel, idPrefix }: SpecimenProps) {
	return (
		<section
			aria-label={translate("newThread.title")}
			data-place="sheet"
			className="absolute inset-x-0 bottom-0 flex h-[78%] flex-col gap-3 rounded-t-overlay border-line border-t bg-panel text-ink shadow-overlay"
		>
			<div data-grabber className="flex h-11 shrink-0 items-center justify-center">
				<span aria-hidden="true" className="h-1 w-10 rounded-full bg-line" />
			</div>
			<div className="px-4">
				<Heading channel={channel.name} closable />
			</div>
			<NewThreadFormView
				form={form}
				channel={channel.name}
				idPrefix={idPrefix}
				handlers={noHandlers}
				narrow
			/>
		</section>
	);
}

/** One screen of the channel: the header with the button, and the list. */
function ChannelScreenView({
	channel,
	narrow = false,
	expanded,
}: {
	channel: ChannelSample;
	narrow?: boolean;
	expanded?: boolean;
}) {
	return (
		<section
			aria-label={channel.name}
			className={cx("flex min-w-0 flex-1 flex-col gap-4", narrow ? "p-4" : "p-5")}
		>
			<ChannelHeaderView channel={channel} narrow={narrow}>
				<NewThreadButtonView narrow={narrow} {...(expanded !== undefined ? { expanded } : {})} />
			</ChannelHeaderView>
			<ChannelThreadsView channel={channel} narrow={narrow} />
		</section>
	);
}

/** The channel as it is with nothing open: the New thread button in its header, and a phone's version. */
export function ChannelView({
	channel,
	narrow = false,
}: {
	channel: ChannelSample;
	narrow?: boolean;
}) {
	return <ChannelScreenView channel={channel} narrow={narrow} />;
}

/** The dialog over the scrimmed channel. */
export function DialogSceneView(props: SpecimenProps) {
	return (
		<div className="relative flex min-h-[44rem] bg-surface">
			<ChannelScreenView channel={props.channel} expanded />
			<div aria-hidden="true" className="absolute inset-0 bg-scrim" />
			<div className="absolute inset-0 flex items-center justify-center p-4">
				<DialogFormView {...props} />
			</div>
		</div>
	);
}

/** A phone, 390 × 844: the channel, and over it the sheet. */
export function PhoneSceneView(props: SpecimenProps) {
	return (
		<div
			data-phone="sheet"
			className="relative flex h-[52.75rem] w-[24.375rem] shrink-0 flex-col overflow-clip bg-surface"
		>
			<ChannelScreenView channel={props.channel} narrow expanded />
			<div aria-hidden="true" className="absolute inset-0 bg-scrim" />
			<SheetFormView {...props} />
		</div>
	);
}
