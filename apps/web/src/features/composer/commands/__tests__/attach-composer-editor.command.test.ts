import type { UnknownAction } from "@reduxjs/toolkit";
import { describe, expect, it } from "vitest";
import type { MarkdownEditorHandle } from "@/shared/ui/markdown-editor";
import type { IComposerEditorAdapter } from "../../adapters/composer-editor.adapter";
import {
	AttachComposerEditorCommand,
	createAttachComposerEditorHandler,
} from "../attach-composer-editor.command";

const idle: IComposerEditorAdapter = {
	attach: () => {},
	format: () => {},
	replaceBeforeCaret: () => {},
	focus: () => {},
};

describe("AttachComposerEditorCommand handler", () => {
	it("is a local command that hands the editor's handle to the adapter and dispatches nothing", () => {
		const editor = { focus: () => {} } as unknown as MarkdownEditorHandle;
		const command = AttachComposerEditorCommand({ scope: "c1", editor });
		expect(command).toMatchObject({ type: "attach_composer_editor", kind: "local" });
		const dispatched: UnknownAction[] = [];
		const attached: [string, MarkdownEditorHandle | null][] = [];
		const editors: IComposerEditorAdapter = {
			...idle,
			attach: (scope: string, handle: MarkdownEditorHandle | null) =>
				attached.push([scope, handle]),
		};
		const handler = createAttachComposerEditorHandler(editors);

		void handler(command, { dispatch: (a) => dispatched.push(a) });
		void handler(AttachComposerEditorCommand({ scope: "c1", editor: null }), {
			dispatch: (a) => dispatched.push(a),
		});

		expect(attached).toEqual([
			["c1", editor],
			["c1", null],
		]);
		expect(dispatched).toEqual([]);
	});
});
