import { describe, expect, it } from "vitest";
import type { OverviewReference } from "@/features/references";
import type { CatalogCommand, FormDraft } from "../../types/extensions.types";
import {
	argsToSend,
	generalRefusal,
	hasReferenceArgument,
	hubPromptOf,
	isRunnable,
	picksAndRuns,
	refusalOf,
	refusalText,
	refusedArgument,
	toFormFields,
	withValue,
} from "../form.mapper";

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

const draft = (values: Record<string, string> = {}, extra: Partial<FormDraft> = {}): FormDraft => ({
	values,
	refusal: null,
	tried: false,
	...extra,
});

describe("toFormFields", () => {
	it("builds a field per declared argument: text, number, a choice with its default", () => {
		const [ticket, depth] = toFormFields(gate, draft(), false);
		expect(ticket).toMatchObject({
			id: "ticket",
			label: "Ticket",
			description: "The ticket number",
			required: true,
			kind: "number",
			value: "",
		});
		expect(depth).toMatchObject({
			id: "depth",
			required: false,
			kind: "choice",
			value: "short",
			options: [
				{ value: "short", label: "short" },
				{ value: "long", label: "long" },
			],
		});
	});

	it("shows what was typed over the default, and offers none for an optional choice without one", () => {
		const optional = {
			...gate,
			args: [{ ...(gate.args[1] ?? never()), default: "" }],
		};
		const [depth] = toFormFields(optional, draft({ depth: "long" }), false);
		expect(depth?.value).toBe("long");
		expect(depth?.options[0]).toEqual({ value: "", label: "None" });
	});

	it("makes a boolean a choice of true and false", () => {
		const flag = {
			...gate,
			args: [
				{
					id: "dry",
					title: "Dry run",
					description: "",
					type: "boolean" as const,
					required: false,
					default: "false",
					options: [],
					kinds: [],
				},
			],
		};
		expect(toFormFields(flag, draft(), false)[0]).toMatchObject({
			kind: "choice",
			options: [
				{ value: "true", label: "true" },
				{ value: "false", label: "false" },
			],
		});
	});

	it("says what is wrong only once the person tried to run", () => {
		expect(toFormFields(gate, draft(), false)[0]?.error).toBe("");
		expect(toFormFields(gate, draft({}, { tried: true }), true)[0]?.error).toBe(
			"Ticket is required.",
		);
		expect(toFormFields(gate, draft({ ticket: "x1" }), true)[0]?.error).toBe(
			"Ticket must be a whole number.",
		);
		expect(toFormFields(gate, draft({ ticket: "4", depth: "deep" }), true)[1]?.error).toBe(
			"Pick one of the options for Depth.",
		);
	});

	it("lands the hub's refusal on the argument it names, with the hint", () => {
		const refusal = refusalOf({
			code: "invalid_argument",
			title: "Unprocessable Entity",
			detail: 'the argument ticket is not valid: "x1" is not an integer',
			hint: "Fix the value and run the command again.",
			fields: [
				{ field: "/args/ticket", code: "invalid_argument", detail: '"x1" is not an integer' },
			],
		});
		const fields = toFormFields(gate, draft({ ticket: "4" }, { refusal }), false);
		expect(fields[0]?.error).toBe(
			'the argument ticket is not valid: "x1" is not an integer Fix the value and run the command again.',
		);
		expect(fields[1]?.error).toBe("");
		expect(generalRefusal(gate, draft({}, { refusal }))).toBeNull();
	});
});

describe("refusalOf, refusedArgument and generalRefusal", () => {
	const missing = {
		code: "missing_argument",
		title: "Unprocessable Entity",
		fields: [{ field: "/args/ticket", code: "missing_argument", detail: "required" }],
	};

	it("reads the argument from the field the hub names, never from the message", () => {
		expect(refusalOf(missing)).toEqual({
			code: "missing_argument",
			title: "Unprocessable Entity",
			detail: "",
			hint: "",
			field: "ticket",
		});
		expect(refusedArgument(gate, refusalOf(missing))).toBe("ticket");
		// A message that names an argument is not a field.
		const worded = refusalOf({
			code: "invalid_argument",
			title: "the argument ticket is not valid",
		});
		expect(worded.field).toBe("");
		expect(refusedArgument(gate, worded)).toBeNull();
		expect(refusedArgument(gate, null)).toBeNull();
	});

	it("unescapes the pointer, and names no argument for a field elsewhere or one the form lacks", () => {
		const named = (field: string) =>
			refusalOf({ ...missing, fields: [{ field, code: "unknown_argument", detail: "" }] }).field;
		expect(named("/args/a~1b~0c")).toBe("a/b~c");
		expect(named("/thread")).toBe("");
		expect(named("/args/")).toBe("");
		expect(
			refusedArgument(
				gate,
				refusalOf({
					...missing,
					fields: [{ field: "/args/nope", code: "unknown_argument", detail: "" }],
				}),
			),
		).toBeNull();
	});

	it("keeps a refusal that is about no field for the form's own line, with what the hub said", () => {
		const gone = refusalOf({
			code: "command_not_found",
			title: "Not Found",
			detail: "no such command",
			hint: "Link it again.",
		});
		expect(generalRefusal(gate, draft({}, { refusal: gone }))).toEqual(gone);
		expect(refusalText(gone)).toBe("no such command Link it again.");
		expect(refusalText({ ...gone, detail: "" })).toBe("Not Found Link it again.");
		expect(generalRefusal(gate, draft())).toBeNull();
	});

	it("says in its own words that an admin turned the command off, with the hub's hint (#738)", () => {
		const off = refusalOf({
			code: "command_turned_off",
			title: "Conflict",
			detail: "an admin turned this command off",
			hint: "Ask an admin of this hub to turn it on again.",
		});
		expect(refusalText(off)).toBe(
			"An admin turned this command off. Ask an admin of this hub to turn it on again.",
		);
	});
});

describe("isRunnable and argsToSend", () => {
	it("is runnable once every required argument has a valid value", () => {
		expect(isRunnable(gate, draft())).toBe(false);
		expect(isRunnable(gate, draft({ ticket: "430" }))).toBe(true);
		expect(isRunnable(standup, draft())).toBe(true);
	});

	it("sends every argument that has a value, defaults included, and none that is empty", () => {
		expect(argsToSend(gate, draft({ ticket: " 430 " }))).toEqual({ ticket: "430", depth: "short" });
		expect(argsToSend(gate, draft({ ticket: "1", depth: "long" }))).toEqual({
			ticket: "1",
			depth: "long",
		});
		expect(argsToSend(standup, draft())).toEqual({});
	});
});

function never(): never {
	throw new Error("fixture");
}

/** The hub's `/review` (#732): one required reference that takes a pull request. */
const review: CatalogCommand = {
	extensionId: "hub",
	extensionName: "Hub",
	source: "hub",
	prompt: "",
	id: "review",
	title: "Review a pull request",
	description: "",
	effects: "read",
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

const item = (over: Partial<OverviewReference>): OverviewReference => ({
	kind: "pull_request",
	repo: "acme/web-app",
	number: 812,
	url: "https://github.com/acme/web-app/pull/812",
	label: "acme/web-app#812",
	title: "Fix login",
	state: "open",
	source: "webhook",
	author: null,
	reviewers: [],
	withheld: [],
	linkedBy: "message",
	provider: "github",
	status: null,
	stateType: null,
	assignee: null,
	priority: null,
	ci: { state: "passed", done: 5, total: 5, failed: 0 },
	...over,
});

const threadRefs = {
	items: [
		item({}),
		item({
			kind: "issue",
			number: 77,
			label: "acme/web-app#77",
			url: "https://github.com/acme/web-app/issues/77",
			ci: null,
		}),
		item({
			kind: "either",
			number: 9,
			label: "acme/api#9",
			title: null,
			state: "unknown",
			ci: null,
		}),
	],
	loading: false,
};

describe("a reference argument (#732)", () => {
	it("offers the thread's pull requests with their state and CI, leaving out the issues", () => {
		const [pr] = toFormFields(review, draft(), false, threadRefs);
		expect(pr?.kind).toBe("reference");
		expect(pr?.referencesNote).toBe("");
		expect(pr?.references.map((r) => r.value)).toEqual(["acme/web-app#812", "acme/api#9"]);
		expect(pr?.references[0]).toMatchObject({
			itemKey: "acme/web-app#812",
			// The title is in the tag (#835), not beside it.
			tag: {
				kind: "pull",
				title: "Fix login",
				state: { label: "Open" },
				ci: { status: "passed" },
			},
			selected: false,
		});
	});

	it("offers both kinds when it lists none, and marks the one picked", () => {
		const either = {
			...review,
			args: [{ ...(review.args[0] ?? never()), kinds: [] }],
		};
		const [pr] = toFormFields(either, draft({ pr: "ACME/web-app#77" }), false, threadRefs);
		expect(pr?.references.map((r) => r.value)).toEqual([
			"acme/web-app#812",
			"acme/web-app#77",
			"acme/api#9",
		]);
		expect(pr?.references.find((r) => r.selected)?.value).toBe("acme/web-app#77");
	});

	it("never offers a commit (#850): a command's reference is a pull request or an issue", () => {
		const commit = item({
			kind: "commit",
			number: 0,
			label: "acme/web-app@4e1c9d2",
			url: "https://github.com/acme/web-app/commit/4e1c9d2",
			sha: "4e1c9d2",
			state: "unknown",
			ci: null,
		});
		const withCommit = { items: [...threadRefs.items, commit], loading: false };
		const anything = { ...review, args: [{ ...(review.args[0] ?? never()), kinds: [] }] };
		expect(
			toFormFields(anything, draft(), false, withCommit)[0]?.references.map((r) => r.value),
		).toEqual(["acme/web-app#812", "acme/web-app#77", "acme/api#9"]);
	});

	it("says it is reading, then that the thread has none it takes", () => {
		expect(
			toFormFields(review, draft(), false, { items: [], loading: true })[0]?.referencesNote,
		).toBe("Reading the thread's pull requests and issues…");
		const issuesOnly = { items: [threadRefs.items[1] ?? never()], loading: false };
		expect(toFormFields(review, draft(), false, issuesOnly)[0]?.referencesNote).toBe(
			"This thread references no pull request yet. Type one below: owner/repo#12, #12 or its URL.",
		);
	});

	it("takes a typed owner/repo#12, #12 or URL, and says how to write anything else", () => {
		for (const typed of [
			"acme/web-app#812",
			"#812",
			"812",
			"https://github.com/acme/web-app/pull/812",
		]) {
			expect(isRunnable(review, draft({ pr: typed }))).toBe(true);
		}
		expect(toFormFields(review, draft({ pr: "the login fix" }), true)[0]?.error).toBe(
			"Pick one of the thread's for Pull request, or write it as owner/repo#12, #12 or its URL.",
		);
		expect(isRunnable(review, draft())).toBe(false);
	});

	it("is read for, and picked to run at once, only where it applies", () => {
		expect(hasReferenceArgument(review)).toBe(true);
		expect(hasReferenceArgument(gate)).toBe(false);
		expect(picksAndRuns(review)).toBe(true);
		expect(picksAndRuns(gate)).toBe(false);
		expect(withValue(draft({}, { tried: true }), "pr", "acme/web-app#812")).toEqual(
			draft({ pr: "acme/web-app#812" }, { tried: true }),
		);
	});
});

describe("hubPromptOf (#738)", () => {
	const prompt = "Write three lines on what your threads did since {{arg.since}}.";

	it("shows a hub command's prompt, as the hub holds it", () => {
		expect(hubPromptOf({ ...review, prompt })).toBe(prompt);
	});

	it("never shows one for a linked command (its prompt stays on its machine), nor for a command that is gone", () => {
		expect(hubPromptOf({ ...gate, prompt })).toBe("");
		expect(hubPromptOf(undefined)).toBe("");
	});

	it("shows nothing for a hub command whose prompt is empty", () => {
		expect(hubPromptOf(review)).toBe("");
	});
});
