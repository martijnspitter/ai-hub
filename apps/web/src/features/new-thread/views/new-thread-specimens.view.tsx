import type { ReactNode } from "react";
import { translate } from "@/core/i18n/translate";
import type {
	FormState,
	NewThreadFormViewModel,
	NewThreadSpecimens,
	PlaceViewModel,
} from "../types/new-thread.types";
import { useNewThreadSpecimens } from "../use-cases/use-new-thread-specimens.use-case";
import {
	ChannelView,
	DialogFormView,
	DialogSceneView,
	InlineFormView,
	InlineSceneView,
	PanelFormView,
	PanelSceneView,
	PhoneSceneView,
} from "./new-thread-places.view";

const states: readonly FormState[] = ["empty", "command", "error"];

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

function Costs({ place }: { place: PlaceViewModel }) {
	return (
		<dl className="grid max-w-5xl gap-x-4 gap-y-1 text-sm sm:grid-cols-[6rem_1fr]">
			{place.costs.map((cost) => (
				<div key={cost.key} className="contents">
					<dt className="font-medium text-ink-muted">{cost.label}</dt>
					<dd>{cost.text}</dd>
				</div>
			))}
		</dl>
	);
}

/** A form of one state, in the place's own container, on the ground it sits on. */
function StateForm({
	place,
	form,
	specimens,
}: {
	place: PlaceViewModel["key"];
	form: NewThreadFormViewModel;
	specimens: NewThreadSpecimens;
}) {
	const props = { form, channel: specimens.channel, idPrefix: `${place}-${form.key}` };
	if (place === "dialog") {
		return (
			<div className="flex justify-center bg-surface-sunken p-4">
				<DialogFormView {...props} />
			</div>
		);
	}
	if (place === "inline") {
		return (
			<div className="bg-surface p-4">
				<InlineFormView {...props} />
			</div>
		);
	}
	return (
		<div className="flex h-[44rem] justify-center bg-surface-sunken p-4">
			<PanelFormView {...props} />
		</div>
	);
}

function Scene({
	place,
	specimens,
}: {
	place: PlaceViewModel["key"];
	specimens: NewThreadSpecimens;
}) {
	const props = {
		form: specimens.forms.filled,
		channel: specimens.channel,
		idPrefix: `${place}-scene`,
	};
	if (place === "dialog") {
		return <DialogSceneView {...props} />;
	}
	return place === "inline" ? <InlineSceneView {...props} /> : <PanelSceneView {...props} />;
}

function PlaceSection({
	place,
	specimens,
}: {
	place: PlaceViewModel;
	specimens: NewThreadSpecimens;
}) {
	return (
		<section
			aria-label={place.heading}
			data-specimen-part={place.key}
			className="flex flex-col gap-4"
		>
			<div className="flex flex-col gap-1">
				<h3 className="font-semibold text-base">{place.heading}</h3>
				<p className="max-w-5xl text-ink-muted text-sm">{place.description}</p>
			</div>
			<Costs place={place} />
			<Frame caption={translate("newThread.specimens.inContext")} part="scene">
				<Scene place={place.key} specimens={specimens} />
			</Frame>
			<div className="grid max-w-5xl items-start gap-4 lg:grid-cols-2">
				{states.map((state) => (
					<Frame key={state} caption={specimens.forms[state].caption} part={state}>
						<StateForm place={place.key} form={specimens.forms[state]} specimens={specimens} />
					</Frame>
				))}
				<Frame
					caption={translate("newThread.specimens.phone")}
					part="phone"
					className="w-fit overflow-clip rounded-panel border border-line"
				>
					<PhoneSceneView
						place={place.key === "inline" ? "inline" : "sheet"}
						form={specimens.forms.filled}
						channel={specimens.channel}
						idPrefix={`${place.key}-phone`}
					/>
				</Frame>
			</div>
		</section>
	);
}

/**
 * The channel without a composer and the New thread form (#769), in the workshop: the channel as it is with nothing
 * open, then the form in three places, each in its states, for the owner to pick one.
 */
export function NewThreadSpecimensView() {
	const { viewModel } = useNewThreadSpecimens();
	return (
		<section
			id="workshop-new-thread"
			aria-labelledby="ws-new-thread"
			data-specimen="ws-new-thread"
			className="flex flex-col gap-8"
		>
			<header className="flex flex-col gap-0.5 border-line border-b pb-1">
				<h2 id="ws-new-thread" className="font-semibold text-lg">
					{viewModel.title}
				</h2>
				<p className="max-w-5xl text-ink-muted text-sm">{viewModel.description}</p>
			</header>
			<section
				aria-label={translate("newThread.specimens.channel")}
				data-specimen-part="channel"
				className="flex flex-col gap-4"
			>
				<div className="flex flex-col gap-1">
					<h3 className="font-semibold text-base">{translate("newThread.specimens.channel")}</h3>
					<p className="max-w-5xl text-ink-muted text-sm">
						{translate("newThread.specimens.channel.description")}
					</p>
				</div>
				<div className="flex max-w-4xl flex-col gap-4">
					<Frame caption={translate("newThread.specimens.channel.button")} part="button">
						<ChannelView channel={viewModel.channel} />
					</Frame>
					<Frame caption={translate("newThread.specimens.channel.folded")} part="folded">
						<ChannelView channel={viewModel.channel} folded />
					</Frame>
					<Frame caption={translate("newThread.specimens.channel.empty")} part="empty">
						<ChannelView channel={viewModel.emptyChannel} />
					</Frame>
				</div>
				<div className="flex flex-wrap items-start gap-4">
					<Frame
						caption={translate("newThread.specimens.channel.button")}
						part="phone-button"
						className="w-fit overflow-clip rounded-panel border border-line"
					>
						<div className="h-[28rem] w-[24.375rem] bg-surface">
							<ChannelView channel={viewModel.channel} narrow />
						</div>
					</Frame>
					<Frame
						caption={translate("newThread.specimens.channel.folded")}
						part="phone-folded"
						className="w-fit overflow-clip rounded-panel border border-line"
					>
						<div className="h-[28rem] w-[24.375rem] bg-surface">
							<ChannelView channel={viewModel.channel} folded narrow />
						</div>
					</Frame>
				</div>
			</section>
			{viewModel.places.map((place) => (
				<PlaceSection key={place.key} place={place} specimens={viewModel} />
			))}
		</section>
	);
}
