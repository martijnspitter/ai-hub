import { describe, expect, it } from "vitest";
import { codeLanguage, diffLineKind, fenceLanguage } from "../code-languages";

describe("fenceLanguage", () => {
	it("reads the language a fence names, as written", () => {
		expect(fenceLanguage(["language-go"])).toBe("go");
		expect(fenceLanguage("language-TS other")).toBe("TS");
		expect(fenceLanguage(undefined)).toBeNull();
		expect(fenceLanguage(["other"])).toBeNull();
	});
});

describe("codeLanguage", () => {
	it("maps fence names and aliases to the grammars we highlight", () => {
		expect(codeLanguage("go")).toBe("go");
		expect(codeLanguage("ts")).toBe("typescript");
		expect(codeLanguage("TS")).toBe("typescript");
		expect(codeLanguage("bash")).toBe("shellscript");
		expect(codeLanguage("diff")).toBe("diff");
	});

	it("leaves unlabelled fences and languages we don't know as plain text", () => {
		expect(codeLanguage(null)).toBeNull();
		expect(codeLanguage("klingon")).toBeNull();
		expect(codeLanguage("mermaid")).toBeNull();
	});
});

describe("diffLineKind", () => {
	it("marks added and removed lines, not the file headers", () => {
		expect(diffLineKind("+ const a = 1;")).toBe("added");
		expect(diffLineKind("- const a = 0;")).toBe("removed");
		expect(diffLineKind("+++ b/main.go")).toBeNull();
		expect(diffLineKind("--- a/main.go")).toBeNull();
		expect(diffLineKind(" unchanged")).toBeNull();
	});
});
