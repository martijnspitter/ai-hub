import type { ReactNode } from "react";
import { translate } from "@/core/i18n/translate";
import { cx } from "@/shared/lib/cx";
import { IconButton } from "@/shared/ui/icon-button";
import { ScrollArea } from "@/shared/ui/scroll-area";
import { SidePanel } from "@/shared/ui/side-panel";
import type { ChannelSample, NewThreadFormViewModel } from "../types/new-thread.types";
import {
	ChannelHeaderView,
	ChannelThreadsView,
	FoldedNewThreadView,
	NewThreadButtonView,
} from "./new-thread-channel.view";
import { NewThreadFooterView, NewThreadFormView } from "./new-thread-form.view";

interface PlaceProps {
	form: NewThreadFormViewModel;
	channel: ChannelSample;
	/** Makes the ids of this copy of the form unique on the page. */
	idPrefix: string;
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

/** A: the dialog's popup as `shared/ui/dialog.tsx` draws it (wide), in the page instead of over it. */
export function DialogFormView({ form, channel, idPrefix }: PlaceProps) {
	return (
		<section
			aria-label={translate("newThread.title")}
			data-place="dialog"
			className="flex w-full max-w-xl flex-col gap-4 rounded-overlay border border-line bg-surface p-5 text-ink shadow-overlay"
		>
			<Heading channel={channel.name} />
			<NewThreadFormView form={form} channel={channel.name} idPrefix={idPrefix} />
			<NewThreadFooterView form={form} />
		</section>
	);
}

/** A and C on a phone: the bottom sheet (78% high, grabber), the footer pinned under the fields that scroll. */
function SheetFormView({ form, channel, idPrefix }: PlaceProps) {
	return (
		<section
			aria-label={translate("newThread.title")}
			data-place="sheet"
			className="absolute inset-x-0 bottom-0 flex h-[78%] flex-col rounded-t-overlay border-line border-t bg-panel text-ink shadow-overlay"
		>
			<div data-grabber className="flex h-11 shrink-0 items-center justify-center">
				<span aria-hidden="true" className="h-1 w-10 rounded-full bg-line" />
			</div>
			<div className="px-4 pb-3">
				<Heading channel={channel.name} />
			</div>
			<ScrollArea surface="panel" className="flex-1" viewportClassName="px-4 pb-4">
				<NewThreadFormView form={form} channel={channel.name} idPrefix={idPrefix} narrow />
			</ScrollArea>
			<div className="border-line border-t px-4 pt-3 pb-[max(1rem,env(safe-area-inset-bottom))]">
				<NewThreadFooterView form={form} narrow />
			</div>
		</section>
	);
}

/** B: the form unfolded in place, at the top of the list; the list moves down. */
export function InlineFormView({
	form,
	channel,
	idPrefix,
	narrow = false,
}: PlaceProps & { narrow?: boolean }) {
	return (
		<section
			aria-label={translate("newThread.title")}
			data-place="inline"
			className={cx(
				"flex flex-col gap-4 rounded-panel border border-line bg-surface p-4 shadow-panel",
				narrow && "p-3",
			)}
		>
			<Heading channel={channel.name} closable />
			<NewThreadFormView form={form} channel={channel.name} idPrefix={idPrefix} narrow={narrow} />
			<NewThreadFooterView form={form} narrow={narrow} />
		</section>
	);
}

/** C: the form in the channel's side panel (288px, the standard width), its footer pinned under the fields. */
export function PanelFormView({ form, channel, idPrefix }: PlaceProps) {
	return (
		<SidePanel
			contained
			aria-label={translate("newThread.title")}
			data-place="panel"
			className="h-full"
		>
			<Heading channel={channel.name} closable />
			<ScrollArea surface="panel" className="flex-1" viewportClassName="pt-2 pb-2">
				<NewThreadFormView form={form} channel={channel.name} idPrefix={idPrefix} />
			</ScrollArea>
			<NewThreadFooterView form={form} showKey={false} />
		</SidePanel>
	);
}

/** One screen of the channel: the header (with the button, A and C) and the list, with what sits above its threads. */
function ChannelScreenView({
	channel,
	narrow = false,
	button = true,
	expanded,
	lead,
}: {
	channel: ChannelSample;
	narrow?: boolean;
	/** The header carries the New thread button (A and C). */
	button?: boolean;
	expanded?: boolean;
	lead?: ReactNode;
}) {
	return (
		<section
			aria-label={channel.name}
			className={cx("flex min-w-0 flex-1 flex-col gap-4", narrow ? "p-4" : "p-5")}
		>
			<ChannelHeaderView channel={channel} narrow={narrow}>
				{button && (
					<NewThreadButtonView narrow={narrow} {...(expanded !== undefined ? { expanded } : {})} />
				)}
			</ChannelHeaderView>
			<ChannelThreadsView channel={channel} narrow={narrow} lead={lead} />
		</section>
	);
}

/** The channel as it is with nothing open: a button (A and C) or the folded line (B), and a phone's version of both. */
export function ChannelView({
	channel,
	folded = false,
	narrow = false,
}: {
	channel: ChannelSample;
	/** B: the folded line, no button in the header. */
	folded?: boolean;
	narrow?: boolean;
}) {
	return (
		<ChannelScreenView
			channel={channel}
			narrow={narrow}
			button={!folded}
			lead={folded ? <FoldedNewThreadView channel={channel.name} narrow={narrow} /> : undefined}
		/>
	);
}

/** A in the channel: the dialog over the scrimmed screen. */
export function DialogSceneView(props: PlaceProps) {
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

/** B in the channel: the form unfolded at the top of the list, which moves down. */
export function InlineSceneView(props: PlaceProps) {
	return (
		<div className="flex bg-surface">
			<ChannelScreenView
				channel={props.channel}
				button={false}
				lead={<InlineFormView {...props} />}
			/>
		</div>
	);
}

/** C in the channel: the list beside the panel. */
export function PanelSceneView(props: PlaceProps) {
	return (
		<div className="flex min-h-[44rem] bg-surface">
			<ChannelScreenView channel={props.channel} expanded />
			<PanelFormView {...props} />
		</div>
	);
}

/** A phone, 390 × 844: the channel, and over it the sheet (A, C) or the form in the list (B). */
export function PhoneSceneView({ place, ...props }: PlaceProps & { place: "sheet" | "inline" }) {
	return (
		<div
			data-phone={place}
			className="relative flex h-[52.75rem] w-[24.375rem] shrink-0 flex-col overflow-clip bg-surface"
		>
			{place === "sheet" ? (
				<>
					<ChannelScreenView channel={props.channel} narrow expanded />
					<div aria-hidden="true" className="absolute inset-0 bg-scrim" />
					<SheetFormView {...props} />
				</>
			) : (
				<ScrollArea className="flex-1">
					<ChannelScreenView
						channel={props.channel}
						narrow
						button={false}
						lead={<InlineFormView {...props} narrow />}
					/>
				</ScrollArea>
			)}
		</div>
	);
}
