import { describe, expect, it } from "vitest";
import type { CatalogCommand, FormDraft } from "../../types/extensions.types";
import {
	argsToSend,
	generalRefusal,
	isRunnable,
	refusedArgument,
	toFormFields,
} from "../form.mapper";

/** The example extension's `/gate` (packages/hub-examples): one required argument and one choice with a default. */
const gate: CatalogCommand = {
	extensionId: "acme-flow",
	extensionName: "Acme flow",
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

	it("lands the hub's refusal on the argument its title names, with the hint", () => {
		const refusal = {
			code: "invalid_argument",
			title: "the argument ticket is not valid: must be a number",
			hint: "Fix the value and run the command again.",
		};
		const fields = toFormFields(gate, draft({ ticket: "4" }, { refusal }), false);
		expect(fields[0]?.error).toBe(`${refusal.title} ${refusal.hint}`);
		expect(fields[1]?.error).toBe("");
		expect(generalRefusal(gate, draft({}, { refusal }))).toBeNull();
	});
});

describe("refusedArgument and generalRefusal", () => {
	it("reads the argument from the missing and invalid titles, and none from other refusals", () => {
		const missing = {
			code: "missing_argument",
			title: "the command gate needs the argument ticket",
			hint: "",
		};
		expect(refusedArgument(gate, missing)).toBe("ticket");
		expect(refusedArgument(gate, { ...missing, code: "command_not_found" })).toBeNull();
		expect(
			refusedArgument(gate, { ...missing, title: "the command gate needs the argument nope" }),
		).toBeNull();
		expect(refusedArgument(gate, null)).toBeNull();
	});

	it("keeps a refusal that is about no field for the form's own line", () => {
		const gone = { code: "command_not_found", title: "No such command", hint: "Link it again." };
		expect(generalRefusal(gate, draft({}, { refusal: gone }))).toEqual(gone);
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
