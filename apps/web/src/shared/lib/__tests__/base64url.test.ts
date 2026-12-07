import { describe, expect, it } from "vitest";
import { base64UrlToBytes } from "../base64url";

describe("base64UrlToBytes", () => {
	it("decodes the url-safe alphabet, with or without padding", () => {
		expect([...base64UrlToBytes("-_8")]).toEqual([251, 255]);
		expect([...base64UrlToBytes("-_8=")]).toEqual([251, 255]);
		expect([...base64UrlToBytes("AQID")]).toEqual([1, 2, 3]);
		expect([...base64UrlToBytes("")]).toEqual([]);
	});
});
