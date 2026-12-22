import { markdownEditorLabels } from "@/core/i18n/markdown-editor-labels";
import { translate } from "@/core/i18n/translate";
import { MarkdownEditor } from "@/shared/ui/markdown-editor";

/** What `⌘↵` does in the note: nothing. The note rides with the answer (an option's button), so there is nothing to submit. */
const noSubmit = () => undefined;

/**
 * The "Add a note" field of an ask (#406), on its card and on its inbox item: it opens focused, below the options. The note
 * is Markdown (the Markdown editor, ADR-0040): `↵` is a line, `⌘↵` does nothing. No toolbar: it is a line or two on a card, and
 * the keys (`⌘B`, `⌘⇧K`, `- `, ` ``` `) work as in every field.
 */
export function AskNoteFieldView({
	text,
	maxLength,
	onChange,
}: {
	text: string;
	maxLength: number;
	onChange: (text: string) => void;
}) {
	return (
		<MarkdownEditor
			value={text}
			onChange={onChange}
			onSubmit={noSubmit}
			enter="newline"
			label={translate("card.approval.note")}
			labels={markdownEditorLabels()}
			placeholder={translate("card.approval.notePlaceholder")}
			autoFocus
			maxLength={maxLength}
		/>
	);
}
