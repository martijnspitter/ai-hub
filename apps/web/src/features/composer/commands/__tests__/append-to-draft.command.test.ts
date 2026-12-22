import type { UnknownAction } from "@reduxjs/toolkit";
import { describe, expect, it } from "vitest";
import type { IComposerEditorAdapter } from "../../adapters/composer-editor.adapter";
import { textAppended } from "../../store/drafts.slice";
import { AppendToDraftCommand, createAppendToDraftHandler } from "../append-to-draft.command";

const idle: IComposerEditorAdapter = {
	attach: () => {},
	format: () => {},
	replaceBeforeCaret: () => {},
	focus: () => {},
};

describe("AppendToDraftCommand handler", () => {
	it("is a local command that dispatches textAppended exactly once and puts the caret in the composer", () => {
		const command = AppendToDraftCommand({ scope: "c1", text: "@", separator: " " });
		expect(command).toMatchObject({ type: "append_to_draft", kind: "local" });
		const dispatched: UnknownAction[] = [];
		const focused: string[] = [];
		const editors: IComposerEditorAdapter = {
			...idle,
			focus: (scope: string) => focused.push(scope),
		};

		void createAppendToDraftHandler(editors)(command, { dispatch: (a) => dispatched.push(a) });

		expect(dispatched).toEqual([textAppended({ scope: "c1", text: "@", separator: " " })]);
		expect(focused).toEqual(["c1"]);
	});
});
