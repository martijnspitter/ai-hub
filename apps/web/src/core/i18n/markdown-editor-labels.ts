import type { MarkdownEditorLabels } from "@/shared/ui/markdown-editor";
import { translate } from "./translate";

let labels: MarkdownEditorLabels | undefined;

/**
 * The translated copy of the Markdown editor's toolbar, link bar and paste notice (shared never translates). The same
 * object every time, so the editor is not given new props on each render.
 */
export function markdownEditorLabels(): MarkdownEditorLabels {
	labels ??= {
		toolbar: translate("markdownEditor.toolbar"),
		bold: translate("markdownEditor.bold"),
		italic: translate("markdownEditor.italic"),
		code: translate("markdownEditor.code"),
		strike: translate("markdownEditor.strike"),
		link: translate("markdownEditor.link"),
		bulletList: translate("markdownEditor.bulletList"),
		orderedList: translate("markdownEditor.orderedList"),
		quote: translate("markdownEditor.quote"),
		codeBlock: translate("markdownEditor.codeBlock"),
		newParagraph: translate("markdownEditor.newParagraph"),
		linkAddress: translate("markdownEditor.linkAddress"),
		linkApply: translate("markdownEditor.linkApply"),
		linkRemove: translate("markdownEditor.linkRemove"),
		linkCancel: translate("markdownEditor.linkCancel"),
		linkInvalid: translate("markdownEditor.linkInvalid"),
		pasteNotice: translate("markdownEditor.pasteNotice"),
		pasteAsText: translate("markdownEditor.pasteAsText"),
	};
	return labels;
}
