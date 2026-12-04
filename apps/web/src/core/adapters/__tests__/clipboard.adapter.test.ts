import { describe, expect, it } from "vitest";
import { createClipboardAdapter } from "../clipboard.adapter";

describe("clipboard adapter", () => {
	it("writes the text and says so", async () => {
		const written: string[] = [];
		const adapter = createClipboardAdapter({ writeText: async (text) => void written.push(text) });

		await expect(adapter.writeText("go test ./...")).resolves.toBe(true);
		expect(written).toEqual(["go test ./..."]);
	});

	it("says false when the browser refuses, and when there is no clipboard", async () => {
		const refusing = createClipboardAdapter({
			writeText: () => Promise.reject(new Error("denied")),
		});

		await expect(refusing.writeText("x")).resolves.toBe(false);
		await expect(createClipboardAdapter(undefined).writeText("x")).resolves.toBe(false);
	});
});
