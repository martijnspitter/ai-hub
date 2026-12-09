import { describe, expect, it } from "vitest";
import { formatBytes } from "../bytes";

describe("formatBytes", () => {
	it.each([
		[0, "0 B"],
		[512, "512 B"],
		[1536, "1.5 KB"],
		[2048, "2 KB"],
		[482_344_960, "460 MB"],
		[2_469_606_195, "2.3 GB"],
		[-5, "0 B"],
	])("%i is %s", (bytes, text) => {
		expect(formatBytes(bytes)).toBe(text);
	});
});
