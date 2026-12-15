import type { ReactNode } from "react";
import { translate } from "@/core/i18n/translate";
import type { FormState } from "../types/new-thread-specimens.types";
import { useNewThreadSpecimens } from "../use-cases/use-new-thread-specimens.use-case";
import {
	ChannelView,
	DialogFormView,
	DialogSceneView,
	PhoneSceneView,
} from "./new-thread-places.view";

const states: readonly FormState[] = ["empty", "filled", "command", "error"];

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

/**
 * The channel without a composer and the New thread form (#769), in the workshop: the channel as it is with nothing
 * open, then the form in a dialog, on a phone a sheet, in each of its states.
 */
export function NewThreadSpecimensView() {
	const { viewModel } = useNewThreadSpecimens();
	const sheet = "w-fit overflow-clip rounded-panel border border-line";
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
					<Frame caption={translate("newThread.specimens.channel.empty")} part="empty">
						<ChannelView channel={viewModel.emptyChannel} />
					</Frame>
				</div>
				<Frame
					caption={translate("newThread.specimens.channel.phone")}
					part="phone-button"
					className={sheet}
				>
					<div className="h-[28rem] w-[24.375rem] bg-surface">
						<ChannelView channel={viewModel.channel} narrow />
					</div>
				</Frame>
			</section>
			<section
				aria-label={translate("newThread.specimens.form")}
				data-specimen-part="dialog"
				className="flex flex-col gap-4"
			>
				<div className="flex flex-col gap-1">
					<h3 className="font-semibold text-base">{translate("newThread.specimens.form")}</h3>
					<p className="max-w-5xl text-ink-muted text-sm">
						{translate("newThread.specimens.form.description")}
					</p>
				</div>
				<Frame caption={translate("newThread.specimens.inContext")} part="scene">
					<DialogSceneView
						form={viewModel.forms.filled.form}
						channel={viewModel.channel}
						idPrefix="dialog-scene"
					/>
				</Frame>
				<div className="grid max-w-5xl items-start gap-4 lg:grid-cols-2">
					{states.map((state) => (
						<Frame key={state} caption={viewModel.forms[state].caption} part={state}>
							<div className="flex justify-center bg-surface-sunken p-4">
								<DialogFormView
									form={viewModel.forms[state].form}
									channel={viewModel.channel}
									idPrefix={`dialog-${state}`}
									state={state}
								/>
							</div>
						</Frame>
					))}
					<Frame caption={translate("newThread.specimens.phone")} part="phone" className={sheet}>
						<PhoneSceneView
							form={viewModel.forms.filled.form}
							channel={viewModel.channel}
							idPrefix="dialog-phone"
						/>
					</Frame>
				</div>
			</section>
		</section>
	);
}
