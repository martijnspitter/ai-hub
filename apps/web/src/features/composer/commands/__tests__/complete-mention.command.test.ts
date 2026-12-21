import type { UnknownAction } from "@reduxjs/toolkit";
import { describe, expect, it } from "vitest";
import type { IComposerEditorAdapter } from "../../adapters/composer-editor.adapter";
import { CompleteMentionCommand, createCompleteMentionHandler } from "../complete-mention.command";

const idle: IComposerEditorAdapter = {
	attach: () => {},
	format: () => {},
	replaceBeforeCaret: () => {},
	focus: () => {},
};

describe("CompleteMentionCommand handler", () => {
	it("is a local command that replaces the typed mention in the editor; the editor reports the text, so nothing is dispatched", () => {
		const command = CompleteMentionCommand({ scope: "c1", length: 3, text: "@anna " });
		expect(command).toMatchObject({ type: "complete_mention", kind: "local" });
		const dispatched: UnknownAction[] = [];
		const replaced: [string, number, string][] = [];
		const editors: IComposerEditorAdapter = {
			...idle,
			replaceBeforeCaret: (scope: string, length: number, text: string) =>
				replaced.push([scope, length, text]),
		};

		void createCompleteMentionHandler(editors)(command, { dispatch: (a) => dispatched.push(a) });

		expect(replaced).toEqual([["c1", 3, "@anna "]]);
		expect(dispatched).toEqual([]);
	});
});
