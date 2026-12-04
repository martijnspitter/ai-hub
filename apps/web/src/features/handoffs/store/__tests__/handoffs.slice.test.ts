import { describe, expect, it } from "vitest";
import { bootstrapReceived, signedOut } from "@/core/store/session";
import { viewScopeEnded } from "@/core/store/view-scope";
import {
	handoffAgentsLoaded,
	handoffDraftChanged,
	handoffsReducer,
	selectHandoffAgents,
	selectHandoffDraft,
	selectHandoffMe,
} from "../handoffs.slice";

const state = (...actions: Parameters<typeof handoffsReducer>[1][]) =>
	actions.reduce(handoffsReducer, handoffsReducer(undefined, { type: "@@init" }));
const root = (handoffs: ReturnType<typeof state>) => ({ handoffs });

describe("handoffs slice", () => {
	it("keeps the agents it read, none before", () => {
		expect(selectHandoffAgents(root(state()))).toBeNull();
		const agents = [
			{
				agentId: "agt_bob",
				name: "Bob's agent",
				handle: "bob/agent",
				owner: null,
				description: "",
				tags: [],
				repos: [],
			},
		];
		expect(selectHandoffAgents(root(state(handoffAgentsLoaded(agents))))).toEqual(agents);
	});

	it("merges what is typed into a form by its view scope, and drops it when the scope ends", () => {
		const typed = state(
			handoffDraftChanged({ scope: "s1", change: { open: true } }),
			handoffDraftChanged({ scope: "s1", change: { what: "Add it" } }),
		);
		expect(selectHandoffDraft(root(typed), "s1")).toEqual({ open: true, what: "Add it" });
		expect(selectHandoffDraft(root(typed), "s2")).toBeNull();
		expect(selectHandoffDraft(root(handoffsReducer(typed, viewScopeEnded("s1"))), "s1")).toBeNull();
	});

	it("knows who you are from bootstrap and forgets everything on sign out", () => {
		const boot = bootstrapReceived({
			me: { user: { id: "usr_anna" }, agent: { id: "agt_anna" } },
		} as Parameters<typeof bootstrapReceived>[0]);
		const signedIn = state(boot, handoffDraftChanged({ scope: "s1", change: { open: true } }));
		expect(selectHandoffMe(root(signedIn))).toEqual({ userId: "usr_anna", agentId: "agt_anna" });
		expect(handoffsReducer(signedIn, signedOut())).toEqual(state());
	});
});
