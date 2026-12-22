import { createToken } from "@/core/di/container";
import type { FormatKind, MarkdownEditorHandle } from "@/shared/ui/markdown-editor";

/**
 * The one layer that touches a mounted Markdown editor's handle (ADR-0018, ADR-0040 decision 6): views and use cases never
 * reach into the editor. It knows the editor of each composer by the composer's view scope, so a command (a format key, a
 * completed mention) can act on the field the person is writing in.
 */
export interface IComposerEditorAdapter {
	/** The editor of a composer mounted (its handle) or unmounted (null). */
	attach(scope: string, editor: MarkdownEditorHandle | null): void;
	/** A formatting command on the composer's editor: the same function a toolbar button and a shortcut run. */
	format(scope: string, kind: FormatKind): void;
	/** Replaces the last `length` characters before the caret (the mention being typed) with `text`. */
	replaceBeforeCaret(scope: string, length: number, text: string): void;
	/** Puts the caret in the composer's editor once what changed has rendered. */
	focus(scope: string): void;
}

export const ComposerEditorAdapterToken =
	createToken<IComposerEditorAdapter>("ComposerEditorAdapter");

export function createComposerEditorAdapter(): IComposerEditorAdapter {
	const editors = new Map<string, MarkdownEditorHandle>();
	return {
		attach(scope, editor) {
			if (editor) {
				editors.set(scope, editor);
			} else {
				editors.delete(scope);
			}
		},
		format(scope, kind) {
			editors.get(scope)?.format(kind);
		},
		replaceBeforeCaret(scope, length, text) {
			editors.get(scope)?.replaceBeforeCaret(length, text);
		},
		focus(scope) {
			// The text it is about may not be drawn yet: the editor takes it after the frame.
			requestAnimationFrame(() => editors.get(scope)?.focus());
		},
	};
}
