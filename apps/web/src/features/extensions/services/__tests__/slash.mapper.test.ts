import { describe, expect, it } from "vitest";
import type { CatalogCommand } from "../../types/extensions.types";
import { needsReferencePick, parseSlash, slashIdOf, suggestCommands } from "../slash.mapper";

/** The example extension's `/gate` (packages/hub-examples): one required argument and one choice with a default. */
const gate: CatalogCommand = {
	extensionId: "acme-flow",
	extensionName: "Acme flow",
	source: "linked",
	prompt: "",
	id: "gate",
	title: "Is this needed?",
	description: "Asks whether a ticket still needs doing.",
	effects: "read",
	args: [
		{
			id: "ticket",
			title: "Ticket",
			description: "The ticket number",
			type: "integer",
			required: true,
			default: "",
			options: [],
			kinds: [],
		},
		{
			id: "depth",
			title: "Depth",
			description: "",
			type: "choice",
			required: false,
			default: "short",
			options: ["short", "long"],
			kinds: [],
		},
	],
};

/** A command without arguments. */
const standup: CatalogCommand = {
	extensionId: "acme-flow",
	extensionName: "Acme flow",
	source: "linked",
	prompt: "",
	id: "standup",
	title: "Write my standup",
	description: "Three lines for the team channel.",
	effects: "write",
	args: [],
};

const catalog = [gate, standup];

describe("parseSlash", () => {
	it("fills the first argument from the plain words after the id", () => {
		expect(parseSlash("/gate 430", catalog)).toEqual({ command: gate, args: { ticket: "430" } });
		expect(parseSlash("  /gate 430  ", catalog)?.args).toEqual({ ticket: "430" });
	});

	it("takes the others as key=value, quoted values keeping their spaces", () => {
		expect(parseSlash("/gate 430 depth=long", catalog)?.args).toEqual({
			ticket: "430",
			depth: "long",
		});
		expect(parseSlash('/gate depth="long one" ticket=7', catalog)?.args).toEqual({
			depth: "long one",
			ticket: "7",
		});
	});

	it("lets key=value win over the positional for the same argument", () => {
		expect(parseSlash("/gate 1 ticket=2", catalog)?.args).toEqual({ ticket: "2" });
	});

	it("runs a command without arguments from its bare id", () => {
		expect(parseSlash("/standup", catalog)).toEqual({ command: standup, args: {} });
	});

	it("is null for an unknown id, so it posts as text", () => {
		expect(parseSlash("/xyz 1", catalog)).toBeNull();
		expect(parseSlash("/usr/bin/env", catalog)).toBeNull();
		expect(parseSlash("hello /gate 1", catalog)).toBeNull();
		expect(parseSlash("/gate", [])).toBeNull();
	});

	it("needs the extension's id when two extensions share a command id", () => {
		const other = { ...gate, extensionId: "other-flow", extensionName: "Other" };
		const both = [gate, other];
		expect(slashIdOf(gate, both)).toBe("acme-flow/gate");
		expect(parseSlash("/gate 1", both)).toBeNull();
		expect(parseSlash("/other-flow/gate 1", both)?.command).toBe(other);
	});

	it("gives the bare id to your own command over the hub's, which stays /hub/<id> (ADR-0038 amendment 1)", () => {
		const hubGate: CatalogCommand = {
			...gate,
			extensionId: "hub",
			extensionName: "Hub",
			source: "hub",
		};
		const both = [hubGate, gate];
		expect(slashIdOf(gate, both)).toBe("gate");
		expect(slashIdOf(hubGate, both)).toBe("hub/gate");
		expect(parseSlash("/gate 1", both)?.command).toBe(gate);
		expect(parseSlash("/hub/gate 1", both)?.command).toBe(hubGate);
		// With nothing of yours by that id, the hub's is the bare one.
		expect(parseSlash("/gate 1", [hubGate, standup])?.command).toBe(hubGate);
		// Two of yours sharing it both go in full, and the hub's too.
		const other = { ...gate, extensionId: "other-flow", extensionName: "Other" };
		const three = [hubGate, gate, other];
		expect(three.map((c) => slashIdOf(c, three))).toEqual([
			"hub/gate",
			"acme-flow/gate",
			"other-flow/gate",
		]);
		expect(parseSlash("/gate 1", three)).toBeNull();
	});

	it("names the argument of a command that declares none, so the hub refuses it with its hint", () => {
		expect(parseSlash("/standup monday", catalog)?.args).toEqual({ arg: "monday" });
	});
});

describe("suggestCommands", () => {
	it("lists every command for a bare slash", () => {
		expect(suggestCommands(catalog, "").map((s) => s.handle)).toEqual(["gate", "standup"]);
	});

	it("ranks ids that start with the prefix before titles that contain it", () => {
		expect(suggestCommands(catalog, "st")).toEqual([
			{ handle: "standup", label: "Write my standup" },
		]);
		expect(suggestCommands(catalog, "needed").map((s) => s.handle)).toEqual(["gate"]);
		expect(suggestCommands(catalog, "zzz")).toEqual([]);
	});
});

describe("needsReferencePick (#732)", () => {
	const review: CatalogCommand = {
		...standup,
		extensionId: "hub",
		source: "hub",
		prompt: "",
		id: "review",
		args: [
			{
				id: "pr",
				title: "Pull request",
				description: "",
				type: "reference",
				required: true,
				default: "",
				options: [],
				kinds: ["pull_request"],
			},
		],
	};
	it("opens the form for a bare /review, and runs one that names its pull request", () => {
		const bare = parseSlash("/review", [review]);
		expect(bare && needsReferencePick(bare)).toBe(true);
		const named = parseSlash("/review #812", [review]);
		expect(named && needsReferencePick(named)).toBe(false);
		const gateRun = parseSlash("/gate", [gate]);
		expect(gateRun && needsReferencePick(gateRun)).toBe(false);
	});
});
