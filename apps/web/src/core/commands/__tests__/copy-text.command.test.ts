import type { UnknownAction } from "@reduxjs/toolkit";
import { describe, expect, it } from "vitest";
import { CopyTextCommand, createCopyTextHandler } from "../copy-text.command";

describe("CopyTextCommand handler", () => {
	it("copies the text, resolves to whether it worked and dispatches nothing", async () => {
		const dispatched: UnknownAction[] = [];
		const copied: string[] = [];
		const handler = createCopyTextHandler({
			writeText: async (text) => {
				copied.push(text);
				return true;
			},
		});

		const result = await handler(CopyTextCommand({ text: "make check" }), {
			dispatch: (action) => dispatched.push(action),
		});

		expect(result).toBe(true);
		expect(copied).toEqual(["make check"]);
		expect(dispatched).toEqual([]);
	});
});
