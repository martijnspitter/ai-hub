import { describe, expect, it } from "vitest";
import { extractReferences, githubRepo, referenceFromUrl, splitReferences } from "../references";

const linked = (text: string, repo?: string | null) =>
	splitReferences(text, { repo })
		.filter((segment) => segment.kind === "reference")
		.map((segment) => (segment.kind === "reference" ? segment.reference.label : ""));

describe("splitReferences: full URLs", () => {
	it.each([
		["https://github.com/acme/web-app/pull/12", "acme/web-app#12"],
		["https://github.com/acme/web-app/issues/12", "acme/web-app#12"],
		["https://github.com/acme/web-app/pull/12#issuecomment-123", "acme/web-app#12"],
		["https://github.com/acme/web-app/pull/12#discussion_r456", "acme/web-app#12"],
		["https://github.com/acme/web-app/commit/1a2b3c4d5e6f", "acme/web-app@1a2b3c4"],
	])("%s", (url, label) => {
		const [segment] = splitReferences(url);
		expect(segment).toMatchObject({ kind: "reference", text: url });
		expect(linked(url)).toEqual([label]);
		expect(referenceFromUrl(url)?.url).toBe(url);
	});

	it("flags comments", () => {
		expect(
			referenceFromUrl("https://github.com/acme/web-app/pull/12#issuecomment-1")?.comment,
		).toBe(true);
		expect(referenceFromUrl("https://github.com/acme/web-app/pull/12")?.comment).toBe(false);
	});

	it("leaves trailing punctuation to the text", () => {
		expect(splitReferences("see (https://github.com/acme/web-app/pull/12).")).toEqual([
			{ kind: "text", text: "see (" },
			expect.objectContaining({
				kind: "reference",
				text: "https://github.com/acme/web-app/pull/12",
			}),
			{ kind: "text", text: ")." },
		]);
		expect(linked("https://github.com/acme/web-app/issues/9, then")).toEqual(["acme/web-app#9"]);
	});

	it.each([
		"https://evil.test/acme/web-app/pull/12",
		"https://github.com.evil.test/acme/web-app/pull/12",
		"https://notgithub.com/acme/web-app/pull/12",
		"https://github.com/acme/web-app/pull/12/files",
		"https://github.com/acme/web-app/tree/main",
		"https://github.com/acme/web-app/pull/0",
		"javascript:alert(1)//github.com/acme/web-app/pull/12",
	])("is no reference: %s", (url) => {
		expect(linked(url)).toEqual([]);
		expect(referenceFromUrl(url)).toBeNull();
	});
});

describe("splitReferences: acme/web-app#12", () => {
	it("links to the issue, which GitHub redirects to a pull request", () => {
		const [segment] = splitReferences("acme/web-app#12");
		expect(segment).toMatchObject({
			kind: "reference",
			reference: { url: "https://github.com/acme/web-app/issues/12", label: "acme/web-app#12" },
		});
	});

	it.each([
		"a path like docs/adr#12a",
		"anna@acme/web-app#12",
		"@anna/agent#12",
		"https://x.test/acme/web-app#12",
		"acme/web-app#12a",
		"acme/web-app#012",
	])("is no reference: %s", (text) => {
		expect(linked(text)).toEqual([]);
	});

	it("needs no thread repo", () => {
		expect(linked("fixes acme/web-app#12 and acme/api#3.")).toEqual([
			"acme/web-app#12",
			"acme/api#3",
		]);
	});
});

describe("splitReferences: #12", () => {
	it("is text without a thread repo", () => {
		expect(linked("fix #12")).toEqual([]);
		expect(splitReferences("fix #12")).toEqual([{ kind: "text", text: "fix #12" }]);
	});

	it("is an issue of the thread's repo", () => {
		const [, segment] = splitReferences("fix #12", { repo: "github.com/acme/web-app" });
		expect(segment).toMatchObject({
			kind: "reference",
			text: "#12",
			reference: { url: "https://github.com/acme/web-app/issues/12", label: "acme/web-app#12" },
		});
		expect(linked("(#12) and #13.", "acme/web-app")).toEqual([
			"acme/web-app#12",
			"acme/web-app#13",
		]);
	});

	it("stays text for a repo on another host or no repo", () => {
		expect(linked("#12", "gitlab.com/acme/web-app")).toEqual([]);
		expect(linked("#12", null)).toEqual([]);
	});

	it.each([
		"step #1",
		"Step #1: install",
		"number #2",
		"C#",
		"C# 12",
		"issue #12a",
		"foo#12",
		"a&#123;",
		"#dev",
		"#dev and #general",
		"#0",
		"https://x.test/page#12",
	])("is no reference: %s", (text) => {
		expect(linked(text, "acme/web-app")).toEqual([]);
	});

	it("keeps a hub channel a channel", () => {
		expect(linked("post in #dev, see #12", "acme/web-app")).toEqual(["acme/web-app#12"]);
	});
});

describe("extractReferences", () => {
	const repo = "acme/web-app";
	it("lists each item once, whichever way it was written", () => {
		const body = "See #12, acme/web-app#12 and https://github.com/acme/api/pull/3.";
		expect(extractReferences(body, { repo }).map((r) => r.label)).toEqual([
			"acme/web-app#12",
			"acme/api#3",
		]);
	});

	it("skips inline and fenced code", () => {
		const body = [
			"`acme/web-app#1` and ``#2``",
			"```",
			"https://github.com/acme/web-app/pull/3",
			"```",
			"~~~sh",
			"acme/web-app#4",
			"~~~",
			"but acme/web-app#5 counts",
		].join("\n");
		expect(extractReferences(body, { repo }).map((r) => r.label)).toEqual(["acme/web-app#5"]);
	});
});

describe("githubRepo", () => {
	it("takes the normalised remote or owner/name", () => {
		expect(githubRepo("github.com/acme/web-app")).toBe("acme/web-app");
		expect(githubRepo("acme/web-app")).toBe("acme/web-app");
		expect(githubRepo("gitlab.com/acme/web-app")).toBeNull();
		expect(githubRepo("")).toBeNull();
		expect(githubRepo(undefined)).toBeNull();
	});
});

describe("splitReferences: Linear keys (#643)", () => {
	const linear = new Map([["linear:ENG-1234", "https://linear.app/acme/issue/ENG-1234/fix"]]);
	const links = (text: string, known: ReadonlyMap<string, string> | undefined = linear) =>
		splitReferences(text, { linear: known })
			.filter((segment) => segment.kind === "reference")
			.map((segment) => (segment.kind === "reference" ? segment.reference : null));

	it("links a key the thread knows, in any case, to the issue's page", () => {
		expect(links("See ENG-1234, and eng-1234.")).toMatchObject([
			{
				kind: "linear",
				label: "ENG-1234",
				key: "linear:ENG-1234",
				url: linear.get("linear:ENG-1234"),
			},
			{ kind: "linear", label: "ENG-1234" },
		]);
	});

	it("leaves a key the thread doesn't know, and every key with no connection, as text", () => {
		expect(links("ENG-77 is another")).toEqual([]);
		expect(splitReferences("ENG-1234")).toEqual([{ kind: "text", text: "ENG-1234" }]);
		expect(links("ENG-1234", new Map())).toEqual([]);
	});

	it("is not a key inside a word, a path or a longer number", () => {
		expect(links("xENG-1234 a/ENG-1234 ENG-12345 ENG-1234x")).toEqual([]);
	});
});
