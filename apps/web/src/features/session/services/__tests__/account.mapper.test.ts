import { describe, expect, it } from "vitest";
import { initialsOf } from "../account.mapper";

describe("initialsOf", () => {
	it("takes the first and last word", () => {
		expect(initialsOf("Anna Berg")).toBe("AB");
		expect(initialsOf("anna maria berg")).toBe("AB");
	});
	it("takes one letter from one word", () => {
		expect(initialsOf("anna")).toBe("A");
		expect(initialsOf("  ")).toBe("");
	});
});
