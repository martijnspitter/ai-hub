import { describe, expect, it } from "vitest";
import type { CatalogCommand } from "@/features/extensions";
import { maxMessageLength } from "@/shared/lib/message-length";
import { emptyDraft, type NewThreadDraft } from "../../types/new-thread.types";
import {
	commandLine,
	commandOfDraft,
	messageBody,
	problemsOf,
	refusalOfFailure,
	repoToSend,
	titleAsCommand,
	toFormViewModel,
	toRequest,
} from "../new-thread.mapper";

const gate: CatalogCommand = {
	extensionId: "acme-flow",
	extensionName: "Acme flow",
	source: "linked",
	prompt: "",
	id: "gate",
	title: "Is this needed?",
	description: "",
	effects: "read",
	args: [
		{
			id: "ticket",
			title: "Ticket",
			description: "",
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
const standup: CatalogCommand = {
	extensionId: "hub",
	extensionName: "Hub",
	source: "hub",
	prompt: "Write the standup.",
	id: "standup",
	title: "Standup",
	description: "",
	effects: "write",
	args: [],
};
const review: CatalogCommand = {
	extensionId: "hub",
	extensionName: "Hub",
	source: "hub",
	prompt: "",
	id: "review",
	title: "Review",
	description: "",
	effects: "write",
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
const commands = [gate, standup, review];

const input = { channelRepo: "github.com/acme/web-app", agentHandle: "anna-agent" };
const draft = (change: Partial<NewThreadDraft>): NewThreadDraft => ({ ...emptyDraft, ...change });

describe("messageBody", () => {
	it("makes the title the first line, then the message", () => {
		expect(
			messageBody({
				title: "  Retry queue  ",
				message: "Two retries finish together.",
				askAgent: false,
				agentHandle: "anna-agent",
			}),
		).toBe("Retry queue\n\nTwo retries finish together.");
	});

	it("is the title alone when there is no message", () => {
		expect(
			messageBody({ title: "Retry queue", message: " \n", askAgent: false, agentHandle: "a" }),
		).toBe("Retry queue");
	});

	it("mentions your agent on a line of its own when asked, with or without a message", () => {
		expect(
			messageBody({
				title: "Retry queue",
				message: "Look at it.",
				askAgent: true,
				agentHandle: "anna-agent",
			}),
		).toBe("Retry queue\n\nLook at it.\n\n@anna-agent");
		expect(
			messageBody({ title: "Retry queue", message: "", askAgent: true, agentHandle: "anna-agent" }),
		).toBe("Retry queue\n\n@anna-agent");
	});
});

describe("repoToSend", () => {
	it("sends only a repo that is not the channel's own", () => {
		expect(repoToSend("", "github.com/acme/web-app")).toBeUndefined();
		expect(repoToSend("github.com/acme/web-app", "github.com/acme/web-app")).toBeUndefined();
		expect(repoToSend("github.com/acme/api", "github.com/acme/web-app")).toBe(
			"github.com/acme/api",
		);
		expect(repoToSend("github.com/acme/api", "")).toBe("github.com/acme/api");
	});
});

describe("toRequest", () => {
	it("starts a message with the title as the root's first line, the channel's repo by default", () => {
		expect(toRequest(draft({ title: "Retry queue", message: "Look." }), null, input)).toEqual({
			kind: "message",
			body: "Retry queue\n\nLook.",
			repo: undefined,
		});
	});

	it("sends the repo chosen for the thread", () => {
		expect(
			toRequest(draft({ title: "Retry queue", repo: "github.com/acme/api" }), null, input),
		).toMatchObject({ kind: "message", repo: "github.com/acme/api" });
	});

	it("is not ready without a title, or with too long a body", () => {
		expect(toRequest(draft({ title: "   ", message: "Look." }), null, input)).toBeNull();
		expect(
			toRequest(draft({ title: "x", message: "y".repeat(maxMessageLength) }), null, input),
		).toBeNull();
	});

	it("runs the command chosen with its arguments, defaults filled, and the title when there is one", () => {
		expect(
			toRequest(
				draft({
					mode: "command",
					extensionId: "acme-flow",
					commandId: "gate",
					values: { ticket: "430" },
				}),
				gate,
				input,
			),
		).toEqual({
			kind: "command",
			extensionId: "acme-flow",
			commandId: "gate",
			args: { ticket: "430", depth: "short" },
			title: "",
			repo: undefined,
		});
		expect(
			toRequest(
				draft({ mode: "command", title: " Gate 430 ", values: { ticket: "430" } }),
				gate,
				input,
			),
		).toMatchObject({ kind: "command", title: "Gate 430" });
	});

	it("starts a command's thread in the repo chosen for it, as a message's", () => {
		expect(
			toRequest(
				draft({ mode: "command", values: { ticket: "430" }, repo: "github.com/acme/api" }),
				gate,
				input,
			),
		).toMatchObject({ kind: "command", repo: "github.com/acme/api" });
	});

	it("is not ready while a command lacks a required argument, or when the catalog has none", () => {
		expect(toRequest(draft({ mode: "command" }), gate, input)).toBeNull();
		expect(toRequest(draft({ mode: "command", values: { ticket: "x" } }), gate, input)).toBeNull();
		expect(toRequest(draft({ mode: "command" }), null, input)).toBeNull();
	});

	it("never needs a title for a command, and ignores the message and the agent", () => {
		expect(
			toRequest(draft({ mode: "command", message: "ignored", askAgent: true }), standup, input),
		).toEqual({
			kind: "command",
			extensionId: "hub",
			commandId: "standup",
			args: {},
			title: "",
			repo: undefined,
		});
	});
});

describe("problemsOf", () => {
	it("names the missing title", () => {
		expect(problemsOf(draft({ title: "" }), null, "a").title).toMatch(/title/i);
		expect(problemsOf(draft({ title: "x" }), null, "a").title).toBe("");
	});

	it("flags a command that can't run yet", () => {
		expect(problemsOf(draft({ mode: "command" }), gate, "a").command).toBe(true);
		expect(
			problemsOf(draft({ mode: "command", values: { ticket: "430" } }), gate, "a").command,
		).toBe(false);
	});
});

describe("commandLine", () => {
	it("types the first argument as plain words and the others as key=value, defaults left out", () => {
		expect(commandLine(gate, commands, { ticket: "430", depth: "short" })).toBe("/gate 430");
		expect(commandLine(gate, commands, { ticket: "430", depth: "long" })).toBe(
			"/gate 430 depth=long",
		);
		expect(commandLine(standup, commands, {})).toBe("/standup");
	});

	it("quotes a value with spaces", () => {
		expect(commandLine(gate, commands, { ticket: "two words" })).toBe('/gate "two words"');
	});
});

describe("titleAsCommand", () => {
	it("takes a title that is a command line of the catalog", () => {
		expect(titleAsCommand("/gate 430 depth=long", commands)).toEqual({
			command: gate,
			values: { ticket: "430", depth: "long" },
		});
		expect(titleAsCommand("/standup", commands)?.command).toBe(standup);
	});

	it("leaves any other title alone", () => {
		expect(titleAsCommand("/unknown thing", commands)).toBeNull();
		expect(titleAsCommand("Retry queue", commands)).toBeNull();
	});
});

describe("commandOfDraft", () => {
	it("is the command the draft names, else the first of the catalog, else none", () => {
		expect(commandOfDraft(commands, draft({ extensionId: "hub", commandId: "review" }))).toBe(
			review,
		);
		expect(commandOfDraft(commands, draft({ extensionId: "hub", commandId: "gone" }))).toBe(gate);
		expect(commandOfDraft([], draft({}))).toBeNull();
	});
});

describe("refusalOfFailure", () => {
	const failure = { code: "invalid_request", title: "Invalid", hint: "Fix it." };

	it("puts a refusal on the argument its pointer names", () => {
		expect(
			refusalOfFailure({ ...failure, fields: [{ field: "/args/ticket", code: "x", detail: "no" }] })
				.field,
		).toBe("ticket");
	});

	it("puts a message's refusal on its field", () => {
		const on = (field: string) =>
			refusalOfFailure({ ...failure, fields: [{ field, code: "x", detail: "" }] }).field;
		expect(on("/body")).toBe("@message");
		expect(on("/repo")).toBe("@repo");
		expect(on("/title")).toBe("@title");
	});

	it("leaves one that names no field above the buttons", () => {
		expect(refusalOfFailure(failure).field).toBe("");
	});
});

describe("toFormViewModel", () => {
	const view = (
		change: Partial<NewThreadDraft>,
		over: { commands?: CatalogCommand[]; sending?: boolean } = {},
	) =>
		toFormViewModel({
			draft: draft(change),
			commands: over.commands ?? commands,
			channelRepo: "github.com/acme/web-app",
			agentName: "Anna's agent",
			agentHandle: "anna-agent",
			sending: over.sending ?? false,
		});

	it("starts in the channel's repo, as `acme/web-app`, with nothing wrong shown", () => {
		const form = view({});
		expect(form).toMatchObject({
			mode: "message",
			repo: "acme/web-app",
			channelRepo: "acme/web-app",
			titleError: "",
			messageError: "",
			refusal: "",
			command: null,
			titleMax: 120,
		});
	});

	it("shows the repo chosen, next to the channel's", () => {
		expect(view({ repo: "github.com/acme/api" })).toMatchObject({
			repo: "acme/api",
			channelRepo: "acme/web-app",
		});
	});

	it("shows what is missing only once the person tried", () => {
		expect(view({}).titleError).toBe("");
		expect(view({ tried: true }).titleError).toMatch(/title/i);
	});

	it("draws a command's fields, its line as the title's placeholder and the line the thread starts with", () => {
		const form = view({
			mode: "command",
			extensionId: "acme-flow",
			commandId: "gate",
			values: { ticket: "430" },
		});
		expect(form.command?.id).toBe("acme-flow/gate");
		expect(form.command?.commands.map((c) => c.label)).toEqual(["/gate", "/standup", "/review"]);
		expect(form.command?.fields.map((f) => [f.id, f.value])).toEqual([
			["ticket", "430"],
			["depth", "short"],
		]);
		expect(form.command?.line).toBe("/gate 430");
		expect(form.titlePlaceholder).toBe("/gate 430");
	});

	it("takes a reference from the typed value: a new thread has nothing to pick", () => {
		const form = view({ mode: "command", extensionId: "hub", commandId: "review" });
		const field = form.command?.fields[0];
		expect(field?.kind).toBe("reference");
		expect(field?.references).toEqual([]);
		expect(field?.referencesNote).not.toBe("");
	});

	it("keeps the form in command mode when the catalog has none", () => {
		const form = view({ mode: "command" }, { commands: [] });
		expect(form.command).toEqual({ id: "", commands: [], fields: [], line: "" });
	});

	it("puts the hub's refusal on its field, or above the buttons", () => {
		const refusal = (field: string) => ({
			code: "x",
			title: "Refused",
			detail: "",
			hint: "Try this.",
			field,
		});
		expect(view({ refusal: refusal("@repo") }).repoError).toBe("Refused Try this.");
		expect(view({ refusal: refusal("@message") }).messageError).toBe("Refused Try this.");
		expect(view({ refusal: refusal("") })).toMatchObject({
			refusal: "Refused Try this.",
			repoError: "",
		});
		const onArgument = view({
			mode: "command",
			extensionId: "acme-flow",
			commandId: "gate",
			refusal: refusal("ticket"),
		});
		expect(onArgument.refusal).toBe("");
		expect(onArgument.command?.fields[0]?.error).toBe("Refused Try this.");
	});

	it("says it is sending", () => {
		expect(view({}, { sending: true }).sending).toBe(true);
	});
});
