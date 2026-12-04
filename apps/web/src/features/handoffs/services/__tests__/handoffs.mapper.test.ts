import { describe, expect, it } from "vitest";
import type { HandoffAgent } from "../../types/handoffs.types";
import {
	askableAgents,
	canRequest,
	closedDraft,
	handoffForm,
	handoffRequest,
	maxWhat,
} from "../handoffs.mapper";

const agent = (id: string, name: string, ownerId: string | null): HandoffAgent => ({
	agentId: id,
	name,
	handle: `${name.toLowerCase()}/agent`,
	owner: ownerId ? { id: ownerId, name } : null,
	description: "",
	tags: [],
	repos: [],
});
const me = { userId: "usr_anna", agentId: "agt_anna" };

describe("askableAgents", () => {
	it("lists other people's agents by name, never your own or one without an owner", () => {
		const agents = [
			agent("agt_zoe", "Zoe", "usr_zoe"),
			agent("agt_anna", "Anna", "usr_anna"),
			agent("agt_bob", "Bob", "usr_bob"),
			agent("agt_sub", "Sub", "usr_anna"),
			agent("agt_none", "Orphan", null),
		];
		expect(askableAgents(agents, me).map((a) => a.agentId)).toEqual(["agt_bob", "agt_zoe"]);
	});
});

describe("handoff form", () => {
	it("is closed and empty until something was typed", () => {
		expect(handoffForm(null)).toEqual({ open: false, agent: "", what: "", repo: "" });
		expect(handoffForm({ open: true, what: "x" })).toEqual({
			open: true,
			agent: "",
			what: "x",
			repo: "",
		});
		expect(handoffForm(closedDraft)).toEqual(handoffForm(null));
	});

	it("can be sent once an agent is picked and the work is said within the limit", () => {
		expect(canRequest(null)).toBe(false);
		expect(canRequest({ agent: "bob/agent", what: "  " })).toBe(false);
		expect(canRequest({ what: "Add it" })).toBe(false);
		expect(canRequest({ agent: "bob/agent", what: "Add it" })).toBe(true);
		expect(canRequest({ agent: "bob/agent", what: "x".repeat(maxWhat + 1) })).toBe(false);
		expect(canRequest({ agent: "bob/agent", what: "Add it", repo: "r".repeat(201) })).toBe(false);
	});

	it("sends the trimmed work and repo for the thread", () => {
		expect(
			handoffRequest("msg_1", {
				agent: "bob/agent",
				what: " Add it ",
				repo: " github.com/acme/api ",
			}),
		).toEqual({
			agent: "bob/agent",
			threadId: "msg_1",
			what: "Add it",
			repo: "github.com/acme/api",
		});
	});
});
