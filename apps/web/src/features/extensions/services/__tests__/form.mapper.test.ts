import { describe, expect, it } from "vitest";
import type { CatalogCommand, FormDraft } from "../../types/extensions.types";
import {
	argsToSend,
	generalRefusal,
	isRunnable,
	refusalOf,
	refusalText,
	refusedArgument,
	toFormFields,
} from "../form.mapper";

/** The example extension's `/gate` (packages/hub-examples): one required argument and one choice with a default. */
const gate: CatalogCommand = {
	extensionId: "acme-flow",
	extensionName: "Acme flow",
	source: "linked",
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
		},
		{
			id: "depth",
			title: "Depth",
			description: "",
			type: "choice",
			required: false,
			default: "short",
			options: ["short", "long"],
		},
	],
};

/** A command without arguments. */
const standup: CatalogCommand = {
	extensionId: "acme-flow",
	extensionName: "Acme flow",
	source: "linked",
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
