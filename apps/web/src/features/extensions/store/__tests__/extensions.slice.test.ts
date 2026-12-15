import { describe, expect, it } from "vitest";
import { eventsReceived, type HubEvent } from "@/core/store/events";
import { signedOut } from "@/core/store/session";
import { viewScopeEnded } from "@/core/store/view-scope";
import type { CatalogCommand } from "../../types/extensions.types";
import {
	commandsLoaded,
	extensionsReducer,
	formChanged,
	referencesLoaded,
	selectCommands,
	selectForm,
	selectInvocations,
	selectReferences,
} from "../extensions.slice";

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

const anna = { type: "user", id: "usr_me", handle: "anna", display_name: "Anna" } as const;

function event(seq: number, type: string, payload: object): HubEvent {
	return {
		seq,
		id: `evt_${seq}`,
		type,
		occurred_at: "2026-12-10T09:00:00Z",
		actor: anna,
		subject: "unit:usr_me",
		payload,
	} as HubEvent;
}

const registered = (seq: number, extension_id: string, commands: object[], user_id = "usr_me") =>
	event(seq, "extension.registered", {
		user_id,
		extension_id,
		name: extension_id === "acme-flow" ? "Acme flow" : "Other",
		version: "1.0.0",
		commands,
	});

const declared = (id: string, title: string) => ({
	id,
	kind: "prompt",
	title,
	description: "",
	effects: "read",
	args: [{ id: "since", title: "Since", type: "string", required: false, default: "monday" }],
});

const init = extensionsReducer(undefined, { type: "@@init" });
const root = (extensions: typeof init) => ({ extensions });
const ids = (s: typeof init) => selectCommands(root(s)).map((c) => `${c.extensionId}/${c.id}`);

describe("the catalog", () => {
	it("is seeded by list_commands", () => {
		const s = extensionsReducer(init, commandsLoaded([gate, standup]));
		expect(ids(s)).toEqual(["acme-flow/gate", "acme-flow/standup"]);
		expect(s.loaded).toBe(true);
	});

	it("takes a linked extension from extension.registered, mapped like the read", () => {
		const s = extensionsReducer(
			init,
			eventsReceived([registered(1, "acme-flow", [declared("standup", "Standup")])]),
		);
		expect(selectCommands(root(s))).toEqual([
			{
				extensionId: "acme-flow",
				extensionName: "Acme flow",
				source: "linked",
				prompt: "",
				id: "standup",
				title: "Standup",
				description: "",
				effects: "read",
				args: [
					{
						id: "since",
						title: "Since",
						description: "",
						type: "string",
						required: false,
						default: "monday",
						options: [],
						kinds: [],
					},
				],
			},
		]);
	});

	it("replaces the commands of a re-registered extension in place and leaves the others", () => {
		let s = extensionsReducer(
			init,
			eventsReceived([registered(1, "acme-flow", [declared("a", "A"), declared("b", "B")])]),
		);
		s = extensionsReducer(s, eventsReceived([registered(2, "other-flow", [declared("c", "C")])]));
		s = extensionsReducer(s, eventsReceived([registered(3, "acme-flow", [declared("d", "D")])]));
		expect(ids(s)).toEqual(["acme-flow/d", "other-flow/c"]);
	});

	it("drops an unlinked extension's commands", () => {
		let s = extensionsReducer(
			init,
			eventsReceived([registered(1, "acme-flow", [declared("a", "A")])]),
		);
		s = extensionsReducer(
			s,
			eventsReceived([
				event(2, "extension.unlinked", { user_id: "usr_me", extension_id: "acme-flow" }),
			]),
		);
		expect(ids(s)).toEqual([]);
	});

	it("does not let a read that was overtaken by an event bring an unlinked extension back", () => {
		let s = extensionsReducer(
			init,
			eventsReceived([
				event(2, "extension.unlinked", { user_id: "usr_me", extension_id: "acme-flow" }),
			]),
		);
		s = extensionsReducer(s, commandsLoaded([gate, standup]));
		expect(ids(s)).toEqual([]);
	});

	it("counts only your own unit's events once the bootstrap said who you are", () => {
		let s = extensionsReducer(init, {
			type: "session/bootstrapReceived",
			payload: { me: { user: { id: "usr_me" } } },
		});
		s = extensionsReducer(
			s,
			eventsReceived([registered(1, "acme-flow", [declared("a", "A")], "usr_bob")]),
		);
		expect(ids(s)).toEqual([]);
		s = extensionsReducer(s, eventsReceived([registered(2, "acme-flow", [declared("a", "A")])]));
		expect(ids(s)).toEqual(["acme-flow/a"]);
	});

	it("forgets everything on sign out", () => {
		const s = extensionsReducer(extensionsReducer(init, commandsLoaded([gate])), signedOut());
		expect(s).toEqual(init);
	});
});

describe("the hub's commands, as admins change them (#738)", () => {
	const hubStandup: CatalogCommand = {
		...standup,
		extensionId: "hub",
		extensionName: "Hub",
		source: "hub",
		effects: "read",
		prompt: "Write three lines.",
	};
	const handover: CatalogCommand = {
		...standup,
		extensionId: "acme-oncall",
		extensionName: "On-call",
		source: "hub",
		id: "handover",
		effects: "read",
		prompt: "Write the handover.",
	};
	const seeded = extensionsReducer(init, commandsLoaded([hubStandup, handover, gate, standup]));
	const org = (seq: number, type: string, payload: object) => ({
		...event(seq, type, payload),
		subject: "org",
	});

	it("drops a command an admin turned off at once, only the hub's of that id, and reads again", () => {
		const s = extensionsReducer(
			seeded,
			eventsReceived([
				org(1, "command.turned_off", { extension_id: "hub", command_id: "standup" }),
			]),
		);
		expect(ids(s)).toEqual(["acme-oncall/handover", "acme-flow/gate", "acme-flow/standup"]);
		expect(s.stale).toBe(true);
	});

	it("drops every command of a withdrawn extension, and reads again", () => {
		const s = extensionsReducer(
			seeded,
			eventsReceived([
				org(1, "extension.withdrawn", { extension_id: "acme-oncall", version: "1.2.0" }),
			]),
		);
		expect(ids(s)).toEqual(["hub/standup", "acme-flow/gate", "acme-flow/standup"]);
		expect(s.stale).toBe(true);
	});

	it("reads again when an extension is offered or a command turned on: only the hub knows what it holds", () => {
		for (const e of [
			org(1, "extension.offered", {
				extension_id: "acme-oncall",
				name: "On-call",
				version: "1.3.0",
			}),
			org(1, "command.turned_on", { extension_id: "hub", command_id: "standup" }),
		]) {
			const s = extensionsReducer(seeded, eventsReceived([e]));
			expect(ids(s)).toEqual(ids(seeded));
			expect(s.stale).toBe(true);
		}
	});

	it("is current again once the read answered", () => {
		const stale = extensionsReducer(
			seeded,
			eventsReceived([org(1, "command.turned_on", { extension_id: "hub", command_id: "standup" })]),
		);
		const s = extensionsReducer(stale, commandsLoaded([hubStandup, gate]));
		expect(s.stale).toBe(false);
		expect(ids(s)).toEqual(["hub/standup", "acme-flow/gate"]);
	});
});

describe("invocations", () => {
	const invoked = (seq: number, id: string, extra = {}) =>
		event(seq, "command.invoked", {
			invocation_id: id,
			user_id: "usr_me",
			extension_id: "acme-flow",
			command_id: "gate",
			kind: "prompt",
			effects: "read",
			agent_id: "agt_me",
			invoker_id: "usr_me",
			thread_id: "msg_1",
			...extra,
		});

	it("follows an invocation: queued, running, done", () => {
		let s = extensionsReducer(
			init,
			eventsReceived([invoked(1, "cmi_1", { runner_offline: true })]),
		);
		expect(selectInvocations(root(s)).cmi_1).toMatchObject({
			state: "queued",
			runnerOffline: true,
			threadId: "msg_1",
		});
		s = extensionsReducer(
			s,
			eventsReceived([event(2, "command.started", { invocation_id: "cmi_1", agent_id: "agt_me" })]),
		);
		expect(selectInvocations(root(s)).cmi_1?.state).toBe("running");
		s = extensionsReducer(
			s,
			eventsReceived([
				event(3, "command.finished", { invocation_id: "cmi_1", agent_id: "agt_me", state: "done" }),
			]),
		);
		expect(selectInvocations(root(s)).cmi_1?.state).toBe("done");
	});

	it("keeps the daemon's reason of a failure", () => {
		let s = extensionsReducer(init, eventsReceived([invoked(1, "cmi_1")]));
		s = extensionsReducer(
			s,
			eventsReceived([
				event(2, "command.finished", {
					invocation_id: "cmi_1",
					agent_id: "agt_me",
					state: "failed",
					reason: "the prompt file is missing",
				}),
			]),
		);
		expect(selectInvocations(root(s)).cmi_1).toMatchObject({
			state: "failed",
			reason: "the prompt file is missing",
		});
	});

	it("keeps what the result card needs: the arguments, their references, the declared output, the result (#752)", () => {
		let s = extensionsReducer(
			init,
			eventsReceived([
				invoked(1, "cmi_1", {
					args: { pr: "acme/web-app#812" },
					references: {
						pr: {
							kind: "pull_request",
							repo: "acme/web-app",
							number: 812,
							url: "https://github.com/acme/web-app/pull/812",
							label: "acme/web-app#812",
							state: "open",
							in_thread: true,
						},
					},
					output: {
						layout: "tabs",
						outcomes: ["ready"],
						sections: [
							{ id: "overview", title: "Overview", elements: ["text"], required: true },
							{ id: "findings", title: "Findings", elements: ["finding"], required: false },
						],
					},
				}),
			]),
		);
		expect(selectInvocations(root(s)).cmi_1).toMatchObject({
			args: { pr: "acme/web-app#812" },
			references: [
				{
					kind: "pull_request",
					label: "acme/web-app#812",
					url: "https://github.com/acme/web-app/pull/812",
					state: "open",
				},
			],
			output: {
				layout: "tabs",
				sections: [
					{ id: "overview", title: "Overview" },
					{ id: "findings", title: "Findings" },
				],
			},
			resultMessageId: null,
		});
		s = extensionsReducer(
			s,
			eventsReceived([
				event(2, "command.result_posted", {
					invocation_id: "cmi_1",
					agent_id: "agt_me",
					thread_id: "msg_1",
					message_id: "msg_result",
				}),
			]),
		);
		expect(selectInvocations(root(s)).cmi_1?.resultMessageId).toBe("msg_result");
	});

	it("ignores a start or finish for an invocation it never saw queued", () => {
		const s = extensionsReducer(
			init,
			eventsReceived([event(1, "command.started", { invocation_id: "cmi_9", agent_id: "agt_me" })]),
		);
		expect(selectInvocations(root(s))).toEqual({});
	});
});

describe("forms", () => {
	it("keeps what is typed per view scope and drops it when the view ends", () => {
		let s = extensionsReducer(
			init,
			formChanged({ scope: "s1", change: { values: { ticket: "4" } } }),
		);
		s = extensionsReducer(s, formChanged({ scope: "s1", change: { tried: true } }));
		expect(selectForm(root(s), "s1")).toEqual({
			values: { ticket: "4" },
			refusal: null,
			tried: true,
		});
		expect(extensionsReducer(s, viewScopeEnded("s1")).forms).toEqual({});
	});
});

describe("a form's thread references (#732)", () => {
	it("keeps what was read per view scope and drops it when the view ends", () => {
		const pr = {
			kind: "pull_request",
			repo: "acme/web-app",
			number: 812,
			url: "https://github.com/acme/web-app/pull/812",
			label: "acme/web-app#812",
			title: "Fix login",
			state: "open",
			source: null,
			author: null,
			reviewers: [],
			withheld: [],
			linkedBy: "message",
			provider: null,
			status: null,
			stateType: null,
			assignee: null,
			priority: null,
			ci: null,
		};
		const s = extensionsReducer(init, referencesLoaded({ scope: "s1", items: [pr] }));
		expect(selectReferences(root(s), "s1")).toEqual([pr]);
		expect(selectReferences(root(s), "s2")).toBeUndefined();
		expect(
			selectReferences(root(extensionsReducer(s, viewScopeEnded("s1"))), "s1"),
		).toBeUndefined();
	});
});
