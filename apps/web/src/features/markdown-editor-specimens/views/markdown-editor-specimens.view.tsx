import type { ReactNode } from "react";
import { markdownEditorLabels } from "@/core/i18n/markdown-editor-labels";
import { translate } from "@/core/i18n/translate";
import { MarkdownEditorDemo } from "@/shared/ui/markdown-editor-demo";

function Specimen({
	state,
	label,
	width = "w-[36rem]",
	children,
}: {
	state: string;
	label: string;
	width?: string;
	children: ReactNode;
}) {
	return (
		<div data-state={state} className={`flex ${width} max-w-full flex-col gap-1.5`}>
			<p className="font-medium text-ink-muted text-xs">{label}</p>
			{children}
		</div>
	);
}

function Demo({
	initialValue,
	...props
}: {
	initialValue?: string;
	disabled?: boolean;
	toolbar?: boolean;
	implementation?: "auto" | "textarea";
}) {
	return (
		<MarkdownEditorDemo
			label={translate("markdownEditorSpecimens.sample.label")}
			labels={markdownEditorLabels()}
			placeholder={translate("markdownEditorSpecimens.sample.placeholder")}
			markdownLabel={translate("markdownEditorSpecimens.readout.markdown")}
			sentLabel={translate("markdownEditorSpecimens.readout.sent")}
			caretLabel={translate("markdownEditorSpecimens.readout.caret")}
			completeLabel={translate("markdownEditorSpecimens.complete")}
			boldLabel={translate("markdownEditorSpecimens.bold")}
			{...(initialValue !== undefined ? { initialValue } : {})}
			{...props}
		/>
	);
}

/** The workshop's specimens of the Markdown editor (ADR-0040): its states, the textarea alone, and a phone's width. */
export function MarkdownEditorSpecimensView() {
	const message = translate("markdownEditorSpecimens.sample.message");
	return (
		<section
			id="workshop-markdown-editor"
			aria-labelledby="ws-markdown-editor"
			data-specimen="ws-markdown-editor"
			className="flex flex-col gap-3"
		>
			<header className="flex flex-col gap-0.5 border-line border-b pb-1">
				<h2 id="ws-markdown-editor" className="font-semibold text-lg">
					{translate("markdownEditorSpecimens.title")}
				</h2>
				<p className="max-w-3xl text-ink-muted text-sm">
					{translate("markdownEditorSpecimens.description")}
				</p>
			</header>
			<div data-specimen-part="states" className="flex flex-wrap items-start gap-6 p-1">
				<Specimen state="empty" label={translate("markdownEditorSpecimens.empty")}>
					<Demo toolbar />
				</Specimen>
				<Specimen state="message" label={translate("markdownEditorSpecimens.message")}>
					<Demo toolbar initialValue={message} />
				</Specimen>
				<Specimen state="disabled" label={translate("markdownEditorSpecimens.disabled")}>
					<Demo disabled initialValue={message} />
				</Specimen>
				<Specimen state="textarea" label={translate("markdownEditorSpecimens.textarea")}>
					<Demo toolbar implementation="textarea" initialValue={message} />
				</Specimen>
			</div>
			<div data-specimen-part="phone" className="p-1">
				<Specimen
					state="phone"
					label={translate("markdownEditorSpecimens.phone")}
					width="w-[390px]"
				>
					<div data-frame="phone">
						<Demo toolbar initialValue={message} />
					</div>
				</Specimen>
			</div>
		</section>
	);
}
