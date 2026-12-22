import type { UnknownAction } from "@reduxjs/toolkit";
import { describe, expect, it } from "vitest";
import type { IComposerEditorAdapter } from "../../adapters/composer-editor.adapter";
import { createFormatDraftHandler, FormatDraftCommand } from "../format-draft.command";

const idle: IComposerEditorAdapter = {
	attach: () => {},
	format: () => {},
	replaceBeforeCaret: () => {},
	focus: () => {},
};

describe("FormatDraftCommand handler", () => {
	it("is a local command that formats in the composer's editor and dispatches nothing", () => {
		const command = FormatDraftCommand({ scope: "c1", kind: "bulletList" });
		expect(command).toMatchObject({ type: "format_draft", kind: "local" });
		const dispatched: UnknownAction[] = [];
		const formatted: [string, string][] = [];
		const editors: IComposerEditorAdapter = {
			...idle,
			format: (scope: string, kind: string) => formatted.push([scope, kind]),
		};

		void createFormatDraftHandler(editors)(command, { dispatch: (a) => dispatched.push(a) });

		expect(formatted).toEqual([["c1", "bulletList"]]);
		expect(dispatched).toEqual([]);
	});
});
