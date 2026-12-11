import { describe, expect, it } from "vitest";
import { base64Url, createConnectionInputAdapter } from "../connection-input.adapter";

describe("base64Url", () => {
	it("is URL-safe and unpadded", () => {
		expect(base64Url(new Uint8Array([251, 255, 254]))).toBe("-__-");
		expect(base64Url(new Uint8Array([1]))).toBe("AQ");
	});
});

describe("connection input adapter", () => {
	it("generates a secret of 32 random bytes, 43 URL-safe characters, a different one each time", () => {
		const adapter = createConnectionInputAdapter();
		const a = adapter.generateSecret();
		const b = adapter.generateSecret();
		expect(a).toMatch(/^[A-Za-z0-9_-]{43}$/);
		expect(a).not.toBe(b);
	});

	it("uses the random source it is given", () => {
		const adapter = createConnectionInputAdapter((bytes) => bytes.fill(255));
		expect(adapter.generateSecret()).toBe(`${"_".repeat(42)}8`);
	});

	it("reads the text of a picked file", async () => {
		const adapter = createConnectionInputAdapter();
		expect(await adapter.readTextFile(new Blob(["example-key-body\n"]))).toBe("example-key-body\n");
	});
});
