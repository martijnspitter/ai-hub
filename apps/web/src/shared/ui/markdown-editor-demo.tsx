import { type ReactNode, useRef, useState } from "react";
import { Button } from "./button";
import {
	MarkdownEditor,
	type MarkdownEditorHandle,
	type MarkdownEditorLabels,
} from "./markdown-editor";

export interface MarkdownEditorDemoProps {
	readonly initialValue?: string;
	readonly label: string;
	readonly labels: MarkdownEditorLabels;
	readonly placeholder?: string;
	readonly disabled?: boolean;
	readonly toolbar?: boolean;
	readonly implementation?: "auto" | "textarea";
	/** The captions of the two read-outs below the field. */
	readonly markdownLabel: string;
	readonly sentLabel: string;
	readonly caretLabel: string;
	/** The two buttons that drive the editor through its handle, as an action or a suggestion does. */
	readonly completeLabel: string;
	readonly boldLabel: string;
}

/**
 * A `MarkdownEditor` that holds its own value, with what it reports written out below it: the Markdown, what `↵` sent,
 * the text before the caret. For the workshop and its tests only: a field of the app keeps its value in its draft.
 */
export function MarkdownEditorDemo({
	initialValue = "",
	label,
	labels,
	placeholder,
	disabled,
	toolbar,
	implementation,
	markdownLabel,
	sentLabel,
	caretLabel,
	completeLabel,
	boldLabel,
}: MarkdownEditorDemoProps): ReactNode {
	const editor = useRef<MarkdownEditorHandle>(null);
	const [value, setValue] = useState(initialValue);
	const [sent, setSent] = useState<string[]>([]);
	const [caret, setCaret] = useState("");
	return (
		<div className="flex min-w-0 flex-col gap-2">
			<MarkdownEditor
				value={value}
				onChange={setValue}
				onSubmit={() => {
					setSent((all) => [...all, value]);
					setValue("");
				}}
				onCaretText={(before) => setCaret(`${before.atStart ? "▸ " : ""}${before.text}`)}
				label={label}
				labels={labels}
				handle={editor}
				{...(placeholder !== undefined ? { placeholder } : {})}
				{...(disabled !== undefined ? { disabled } : {})}
				{...(toolbar !== undefined ? { toolbar } : {})}
				{...(implementation !== undefined ? { implementation } : {})}
			/>
			<div className="flex gap-2">
				<Button
					onMouseDown={(event) => event.preventDefault()}
					onClick={() => editor.current?.replaceBeforeCaret(3, "@anna ")}
				>
					{completeLabel}
				</Button>
				<Button
					onMouseDown={(event) => event.preventDefault()}
					onClick={() => editor.current?.format("bold")}
				>
					{boldLabel}
				</Button>
			</div>
			<dl className="grid grid-cols-[auto_1fr] gap-x-3 gap-y-1 text-ink-muted text-xs">
				<dt>{markdownLabel}</dt>
				<dd>
					<pre data-readout="markdown" className="whitespace-pre-wrap font-mono">
						{value}
					</pre>
				</dd>
				<dt>{sentLabel}</dt>
				<dd>
					<ol data-readout="sent" className="list-decimal pl-4 font-mono">
						{sent.map((message, index) => (
							// biome-ignore lint/suspicious/noArrayIndexKey: an append-only log
							<li key={index} className="whitespace-pre-wrap">
								{message}
							</li>
						))}
					</ol>
				</dd>
				<dt>{caretLabel}</dt>
				<dd data-readout="caret" className="font-mono">
					{caret}
				</dd>
			</dl>
		</div>
	);
}
