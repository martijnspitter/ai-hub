import type { UnknownAction } from "@reduxjs/toolkit";
import { describe, expect, it } from "vitest";
import { textAppended } from "../../store/drafts.slice";
import { AppendToDraftCommand, appendToDraftHandler } from "../append-to-draft.command";

describe("AppendToDraftCommand handler", () => {
	it("is a local command that dispatches textAppended exactly once", () => {
		const command = AppendToDraftCommand({ scope: "c1", text: "@", separator: " " });
		expect(command).toMatchObject({ type: "append_to_draft", kind: "local" });
		const dispatched: UnknownAction[] = [];
		void appendToDraftHandler(command, { dispatch: (action) => dispatched.push(action) });
		expect(dispatched).toEqual([textAppended({ scope: "c1", text: "@", separator: " " })]);
	});
});
