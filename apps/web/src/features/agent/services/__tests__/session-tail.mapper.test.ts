import { describe, expect, it } from "vitest";
import type { AgentSession, Runner } from "../../types/agent.types";
import { createSessionTailLookup, sessionTailCommand } from "../session-tail.mapper";

const session = (over: Partial<AgentSession> = {}): AgentSession => ({
	id: "ses_1",
	agentId: "agt_me",
	runnerId: "run_1",
	threadId: "msg_1",
	harness: "pi",
	mode: "talk",
	state: "working",
	holder: null,
	heldUntil: null,
	repo: null,
	note: null,
	createdAt: "2026-12-01T10:00:00Z",
	updatedAt: "2026-12-01T10:01:00Z",
	...over,
});
const runner: Runner = {
	id: "run_1",
	name: "hub daemon on anna-mbp",
	presence: "idle",
	presenceChangedAt: "2026-12-01T10:00:00Z",
	harnesses: [],
	repos: [],
	canServe: [],
	managedClonesBytes: 0,
	isolation: { name: "none", version: "" },
	keepAwake: false,
	keepingAwake: false,
};

describe("sessionTailCommand", () => {
	it("is exactly the command that follows the session", () => {
		expect(sessionTailCommand("ses_01abc")).toBe("hub session tail ses_01abc --follow");
	});
});

describe("createSessionTailLookup", () => {
	const lookup = createSessionTailLookup("agt_me", { ses_1: session() }, { run_1: runner });

	it("gives a session of my own agent, with its runner's name", () => {
		expect(lookup.ofSession("ses_1", "agt_me")).toEqual({
			sessionId: "ses_1",
			runnerName: "hub daemon on anna-mbp",
		});
	});

	it("knows no runner name when the runner or its list is unknown", () => {
		expect(
			createSessionTailLookup("agt_me", { ses_1: session() }, null).ofSession("ses_1", "agt_me"),
		).toEqual({
			sessionId: "ses_1",
			runnerName: null,
		});
		expect(createSessionTailLookup("agt_me", null, null).ofSession("ses_9", "agt_me")).toEqual({
			sessionId: "ses_9",
			runnerName: null,
		});
	});

	it("gives nothing for another person's agent, or before bootstrap", () => {
		expect(lookup.ofSession("ses_1", "agt_anna")).toBeNull();
		expect(createSessionTailLookup(null, null, null).ofSession("ses_1", "agt_me")).toBeNull();
		expect(lookup.ofThread("msg_1", "agt_anna")).toBeNull();
	});

	it("finds my agent's newest open session in a thread", () => {
		const sessions = {
			ses_1: session({ state: "ended", updatedAt: "2026-12-01T10:09:00Z" }),
			ses_2: session({ id: "ses_2", updatedAt: "2026-12-01T10:05:00Z" }),
			ses_3: session({ id: "ses_3", updatedAt: "2026-12-01T10:02:00Z" }),
		};
		expect(
			createSessionTailLookup("agt_me", sessions, { run_1: runner }).ofThread("msg_1", "agt_me")
				?.sessionId,
		).toBe("ses_2");
		expect(lookup.ofThread("msg_other", "agt_me")).toBeNull();
	});
});
