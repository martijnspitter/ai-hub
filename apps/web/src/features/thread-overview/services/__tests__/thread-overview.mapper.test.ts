import { describe, expect, it } from "vitest";
import type { ThreadOverview, Topic, WaitingOn } from "../../types/overview.types";
import {
	foldKeyOf,
	type OverviewContext,
	PEOPLE_SHOWN,
	peopleOf,
	toThreadOverviewViewModel,
} from "../thread-overview.mapper";

const anna = { id: "usr_anna", type: "user", handle: "anna", name: "Anna", ownerId: null };
const agent = {
	id: "agt_anna",
	type: "agent",
	handle: "anna/agent",
	name: "Anna's agent",
	ownerId: "usr_anna",
};

const empty: ThreadOverview = {
	threadId: "msg_1",
	state: "open",
	agents: [],
	waitingOn: [],
	references: [],
	liveEvents: null,
	participants: [],
	subAgents: [],
	overview: { status: "idle", goal: "" },
	topics: {
		counts: { total: 0, done: 0, inProgress: 0, notStarted: 0, stuck: 0, waiting: 0 },
		items: [],
	},
};

const ctx: OverviewContext = {
	myUserId: "usr_anna",
	load: "ready",
	folded: [],
	myMessageIds: new Set(["msg_mine"]),
	canAddSomeone: true,
	now: Date.parse("2026-12-01T10:06:00Z"),
};

const full: ThreadOverview = {
	...empty,
	agents: [
		{
			agentId: agent.id,
			handle: agent.handle,
			name: agent.name,
			ownerName: "Anna",
			state: "working",
			runnerOffline: false,
			askId: null,
			since: "2026-12-01T10:05:00Z",
			queuedCount: 1,
			queuedMessageIds: ["msg_mine"],
		},
	],
	waitingOn: [
		{
			kind: "ask",
			id: "ask_1",
			title: "May I merge #12?",
			state: "open",
			who: [anna],
			since: "2026-12-01T10:30:00Z",
		},
	],
	references: [
		{
			kind: "pull_request",
			repo: "acme/web-app",
			number: 12,
			url: "https://github.com/acme/web-app/pull/12",
			label: "acme/web-app#12",
			title: "Retry migration",
			state: "merged",
			source: null,
			author: null,
			reviewers: [],
			withheld: [],
			linkedBy: null,
			provider: null,
			status: null,
			stateType: null,
			assignee: null,
			priority: null,
			ci: null,
		},
	],
	participants: [anna, agent],
};

const topic = (over: Partial<Topic> & Pick<Topic, "kind" | "id">): Topic => ({
	title: over.id,
	bucket: "in_progress",
	state: "open",
	who: [],
	messageId: null,
	...over,
});

const withTopics = (base: ThreadOverview, items: Topic[]): ThreadOverview => ({
	...base,
	topics: {
		...base.topics,
		counts: {
			total: items.length,
			done: 99,
			inProgress: 99,
			notStarted: 99,
			stuck: 99,
			waiting: 99,
		},
		items,
	},
});

const agentOf = (state: string, extra = {}) =>
	({ ...(full.agents[0] as ThreadOverview["agents"][number]), state, ...extra }) as never;

describe("toThreadOverviewViewModel", () => {
	it("hides every empty section of an empty thread and says so in one line", () => {
		const vm = toThreadOverviewViewModel(empty, ctx);

		expect(vm.status).toBe("ready");
		expect(vm.sections).toEqual([]);
		expect(vm.nothing).toBe(
			"Nothing to track yet: asks, handoffs, open points and links show up here.",
		);
		expect(vm.summary.agents).toMatchObject({ label: "Agents: 0", count: 0, tone: "neutral" });
		expect(vm.summary.waitingOnYou).toBeNull();
	});

	it("shows only the sections that have something, Progress then Links", () => {
		const onlyLinks = toThreadOverviewViewModel(full, ctx);
		expect(onlyLinks.sections).toEqual(["references"]);
		expect(onlyLinks.nothing).toBeNull();
		expect(onlyLinks.references.rows[0]?.tag.state).toMatchObject({
			label: "Merged",
			tone: "accent",
		});

		const both = toThreadOverviewViewModel(
			withTopics(full, [topic({ kind: "step", id: "s1" })]),
			ctx,
		);
		expect(both.sections).toEqual(["progress", "references"]);

		const onlyProgress = toThreadOverviewViewModel(
			withTopics({ ...full, references: [] }, [topic({ kind: "step", id: "s1" })]),
			ctx,
		);
		expect(onlyProgress.sections).toEqual(["progress"]);
	});

	it("marks the sections the person folded, by the key the fold is remembered under", () => {
		const vm = toThreadOverviewViewModel(full, { ...ctx, folded: [foldKeyOf("progress")] });

		expect(vm.progress).toMatchObject({ folded: true, foldKey: "overview.progress" });
		expect(vm.references.folded).toBe(false);
	});

	it("is loading until the first read answers, failed when it didn't, and keeps showing what it had", () => {
		expect(toThreadOverviewViewModel(undefined, { ...ctx, load: "loading" }).status).toBe(
			"loading",
		);
		expect(toThreadOverviewViewModel(undefined, { ...ctx, load: "failed" }).status).toBe("failed");
		expect(toThreadOverviewViewModel(full, { ...ctx, load: "failed" }).status).toBe("ready");
	});

	it("tells the view whether there is a reply box to add someone in", () => {
		expect(toThreadOverviewViewModel(empty, { ...ctx, canAddSomeone: false }).canAddSomeone).toBe(
			false,
		);
	});
});

describe("the agents tag (#652, #690)", () => {
	const tag = (agents: ThreadOverview["agents"], now = ctx.now) =>
		toThreadOverviewViewModel({ ...empty, agents }, { ...ctx, now }).summary.agents;
	const bob = {
		id: "agt_bob",
		type: "agent",
		handle: "bob/agent",
		name: "Bob's agent",
		ownerId: "usr_bob",
	};
	const sub = (
		number: number,
		state: string,
		over: Partial<ThreadOverview["subAgents"][number]> = {},
	): ThreadOverview["subAgents"][number] => ({
		leadId: agent.id,
		leadName: agent.name,
		swarmId: "swm_1",
		number,
		label: `Anna's agent › sub-agent ${number}`,
		state,
		since: "2026-12-01T10:31:05Z",
		...over,
	});

	it("counts the agents the Overview returns, with their lines for the popover", () => {
		const { summary } = toThreadOverviewViewModel(full, ctx);

		expect(summary.agents).toMatchObject({
			label: "Agents: 1 · 1 working",
			count: 1,
			working: 1,
			tone: "neutral",
			icon: null,
			title: "Agents in this thread",
		});
		expect(summary.agents.rows).toEqual([
			{
				id: "agt_anna",
				kind: "working",
				text: "Anna's agent is working…",
				note: null,
				queued: "· your message is next",
				copyTail: null,
				subAgents: [],
			},
		]);
	});

	it("counts an agent that took part and is between turns, as idle, and says nothing after the count", () => {
		const vm = toThreadOverviewViewModel({ ...empty, participants: [anna, agent] }, ctx);

		expect(vm.summary.agents).toMatchObject({ label: "Agents: 1", count: 1, working: 0 });
		expect(vm.summary.agents.rows).toEqual([
			{
				id: "agt_anna",
				kind: "idle",
				text: "Anna's agent · idle",
				note: null,
				queued: null,
				copyTail: null,
				subAgents: [],
			},
		]);
	});

	it("says 0 only when no agent took part: people alone are not agents", () => {
		const vm = toThreadOverviewViewModel({ ...empty, participants: [anna] }, ctx);
		expect(vm.summary.agents).toMatchObject({ label: "Agents: 0", count: 0, rows: [] });
	});

	it("counts an agent in both the people and the activity once, and one only in the activity too", () => {
		const vm = toThreadOverviewViewModel(
			{
				...full,
				participants: [anna, agent, agent],
				agents: [...full.agents, agentOf("working", { agentId: bob.id, name: bob.name })],
			},
			ctx,
		);
		expect(vm.summary.agents).toMatchObject({ label: "Agents: 2 · 2 working", count: 2 });
		expect(vm.summary.agents.rows.map((r) => r.id)).toEqual(["agt_anna", "agt_bob"]);
	});

	it("lists the working agents first, then the idle ones in the order they took part", () => {
		const vm = toThreadOverviewViewModel(
			{
				...empty,
				participants: [agent, anna, bob],
				agents: [agentOf("working", { agentId: bob.id, name: bob.name })],
			},
			ctx,
		);
		expect(vm.summary.agents.rows.map((r) => [r.id, r.kind])).toEqual([
			["agt_bob", "working"],
			["agt_anna", "idle"],
		]);
		expect(vm.summary.agents.label).toBe("Agents: 2 · 1 working");
	});

	it("does not call a failed or stalled agent working", () => {
		const stalledAt = Date.parse("2026-12-01T10:10:00Z");
		const stalled = agentOf("queued", { queuedCount: 0, queuedMessageIds: [] });
		const failed = agentOf("failed", { agentId: "agt_bob" });
		expect(tag([stalled, failed], stalledAt)).toMatchObject({
			label: "Agents: 2",
			count: 2,
			working: 0,
		});
		expect(tag([agentOf("starting")])).toMatchObject({ label: "Agents: 1 · 1 working" });
	});

	it("counts the sub-agents at work of swarms led from the thread, listed under their lead", () => {
		const vm = toThreadOverviewViewModel(
			{
				...empty,
				participants: [anna, agent],
				subAgents: [sub(1, "running"), sub(2, "requested"), sub(3, "stopping")],
			},
			ctx,
		);

		expect(vm.summary.agents).toMatchObject({
			label: "Agents: 4 · 1 working",
			count: 4,
			working: 1,
		});
		expect(vm.summary.agents.rows).toHaveLength(1);
		expect(vm.summary.agents.rows[0]).toMatchObject({ id: "agt_anna", kind: "idle" });
		expect(vm.summary.agents.rows[0]?.subAgents).toEqual([
			{ id: "swm_1/1", kind: "working", text: "Anna's agent › sub-agent 1 · working" },
			{ id: "swm_1/2", kind: "plain", text: "Anna's agent › sub-agent 2 · waiting for a runner" },
			{ id: "swm_1/3", kind: "plain", text: "Anna's agent › sub-agent 3 · stopping" },
		]);
	});

	it("leaves out the sub-agents that ended, and a state it doesn't know reads as its own word", () => {
		const vm = toThreadOverviewViewModel(
			{
				...empty,
				participants: [agent],
				subAgents: [sub(1, "done"), sub(2, "failed"), sub(3, "stopped"), sub(4, "paused")],
			},
			ctx,
		);
		expect(vm.summary.agents).toMatchObject({ label: "Agents: 2", count: 2, tone: "neutral" });
		expect(vm.summary.agents.rows[0]?.subAgents).toEqual([
			{ id: "swm_1/4", kind: "plain", text: "Anna's agent › sub-agent 4 · paused" },
		]);
	});

	it("shows the lead of sub-agents once, even when the hub named it nowhere else", () => {
		const vm = toThreadOverviewViewModel(
			{ ...empty, subAgents: [sub(1, "running"), sub(1, "running", { swarmId: "swm_2" })] },
			ctx,
		);
		expect(vm.summary.agents).toMatchObject({ label: "Agents: 3 · 2 working", count: 3 });
		expect(vm.summary.agents.rows.map((r) => [r.text, r.subAgents.length])).toEqual([
			["Anna's agent · idle", 2],
		]);
	});

	it("puts a working lead's sub-agents under its working line", () => {
		const vm = toThreadOverviewViewModel(
			{ ...full, participants: [bob, agent], subAgents: [sub(2, "running")] },
			ctx,
		);
		expect(vm.summary.agents.rows.map((r) => [r.id, r.kind, r.subAgents.map((s) => s.id)])).toEqual(
			[
				["agt_anna", "working", ["swm_1/2"]],
				["agt_bob", "idle", []],
			],
		);
		expect(vm.summary.agents.label).toBe("Agents: 3 · 2 working");
	});

	it("is amber when an agent is stalled, red when one failed, and the worst wins", () => {
		const stalledAt = Date.parse("2026-12-01T10:10:00Z");
		const stalled = agentOf("queued", { queuedCount: 0, queuedMessageIds: [] });
		const failed = agentOf("failed", { agentId: "agt_bob" });

		expect(tag([stalled], stalledAt)).toMatchObject({ tone: "warning", icon: "waiting" });
		expect(tag([failed])).toMatchObject({ tone: "danger", icon: "blocked" });
		expect(tag([stalled, failed], stalledAt).tone).toBe("danger");
		expect(tag([agentOf("working")]).tone).toBe("neutral");
	});

	it("reads an agent's state the way the working line does", () => {
		const stalled = tag(
			[agentOf("queued", { queuedCount: 0, queuedMessageIds: [] })],
			Date.parse("2026-12-01T10:10:00Z"),
		);
		expect(stalled.rows[0]).toMatchObject({
			kind: "stalled",
			text: "No runner has picked this up yet · 5 min",
		});
		expect(
			tag([agentOf("working", { queuedCount: 3, queuedMessageIds: ["a", "b", "c"] })]).rows[0]
				?.queued,
		).toBe("· 3 messages waiting");
		expect(tag([agentOf("failed")]).rows[0]).toMatchObject({
			kind: "failed",
			text: "Anna's agent couldn't finish.",
		});
	});

	it("offers the terminal command only on my own agent's open session in the thread, idle or not", () => {
		const tails = {
			ofSession: () => null,
			ofThread: (threadId: string, agentId: string) =>
				threadId === "msg_1" && agentId === "agt_anna"
					? {
							sessionId: "ses_1",
							runnerName: "anna-mbp",
							viewers: [],
							label: "Copy terminal command",
							actedNote: null,
						}
					: null,
		};
		const mine = toThreadOverviewViewModel(full, { ...ctx, threadId: "msg_1", tails });
		expect(mine.summary.agents.rows[0]?.copyTail).toEqual({
			sessionId: "ses_1",
			runnerName: "anna-mbp",
			viewers: [],
			label: "Copy terminal command",
			actedNote: null,
		});
		const idle = toThreadOverviewViewModel(
			{ ...empty, participants: [agent, bob] },
			{ ...ctx, threadId: "msg_1", tails },
		);
		expect(idle.summary.agents.rows.map((r) => r.copyTail?.sessionId ?? null)).toEqual([
			"ses_1",
			null,
		]);
		const other = toThreadOverviewViewModel(full, { ...ctx, threadId: "msg_2", tails });
		expect(other.summary.agents.rows[0]?.copyTail).toBeNull();
	});
});

describe("the head (#652)", () => {
	it("has no title of the thread, only the status, the tags and the goal", () => {
		const { summary } = toThreadOverviewViewModel(
			{ ...empty, overview: { status: "running", goal: "Ship it" } },
			ctx,
		);

		expect(summary).not.toHaveProperty("title");
		expect(summary.goal).toEqual({ text: "Ship it", empty: "No goal yet: the agent sets it" });
		expect(summary.status).toMatchObject({ id: "running", tone: "accent" });
	});

	it("says what is missing from the goal", () => {
		expect(toThreadOverviewViewModel(empty, ctx).summary.goal).toEqual({
			text: null,
			empty: "No goal yet: the agent sets it",
		});
		expect(toThreadOverviewViewModel(empty, ctx).summary.status).toMatchObject({
			id: "idle",
			label: "Idle",
			icon: "idle",
		});
	});

	it("keeps a status it doesn't know as its own word", () => {
		const { summary } = toThreadOverviewViewModel(
			{ ...empty, overview: { ...empty.overview, status: "parked" } },
			ctx,
		);

		expect(summary.status).toMatchObject({ id: "parked", label: "parked", tone: "neutral" });
	});

	it("gives every status an icon as well as a tone, so colour is never alone", () => {
		const icons = ["running", "waiting", "blocked", "done", "idle"].map(
			(status) =>
				toThreadOverviewViewModel({ ...empty, overview: { ...empty.overview, status } }, ctx)
					.summary.status.icon,
		);

		expect(new Set(icons).size).toBe(5);
	});
});

describe("Waiting on you (#652)", () => {
	const bob = { id: "usr_bob", type: "user", handle: "bob", name: "Bob", ownerId: null };
	const since = "2026-12-01T10:30:00Z";
	const waitingOn: WaitingOn[] = [
		{ kind: "ask", id: "ask_1", title: "Merge?", state: "open", who: [anna], since },
		{ kind: "handoff", id: "hnd_1", title: "Run it", state: "open", who: [anna, bob], since },
		{ kind: "ask", id: "ask_2", title: "Ship?", state: "open", who: [bob], since },
	];
	const items = [
		topic({ kind: "ask", id: "ask_1", bucket: "waiting", messageId: "msg_a" }),
		topic({ kind: "handoff", id: "hnd_1", bucket: "waiting" }),
		topic({ kind: "ask", id: "ask_2", bucket: "waiting", messageId: "msg_b" }),
	];
	const thread = withTopics({ ...empty, waitingOn }, items);

	it("counts what waits on me and jumps to the first one's message", () => {
		const { waitingOnYou } = toThreadOverviewViewModel(thread, ctx).summary;

		expect(waitingOnYou).toEqual({ label: "Waiting on you: 2", count: 2, messageId: "msg_a" });
	});

	it("is absent when nothing waits on me, or I am not known", () => {
		expect(
			toThreadOverviewViewModel(thread, { ...ctx, myUserId: "usr_carl" }).summary.waitingOnYou,
		).toBeNull();
		expect(
			toThreadOverviewViewModel(thread, { ...ctx, myUserId: null }).summary.waitingOnYou,
		).toBeNull();
		expect(toThreadOverviewViewModel(empty, ctx).summary.waitingOnYou).toBeNull();
	});
});

describe("progress (#278, #652)", () => {
	const since = "2026-12-01T10:30:00Z";
	const items: Topic[] = [
		topic({ kind: "open_point", id: "msg_1", title: "Wording", bucket: "in_progress" }),
		topic({ kind: "reference", id: "msg_link", title: "acme/web-app#7", bucket: "done" }),
		topic({ kind: "step", id: "s1", title: "Schema", bucket: "done" }),
		topic({
			kind: "ask",
			id: "ask_1",
			title: "Merge?",
			bucket: "waiting",
			who: [anna],
			messageId: "msg_a",
		}),
		topic({ kind: "handoff", id: "hnd_1", title: "Run it", bucket: "stuck" }),
		topic({ kind: "mystery", id: "x_1", title: "Odd", bucket: "parked" }),
	];
	const waitingOn: WaitingOn[] = [
		{ kind: "ask", id: "ask_1", title: "Merge?", state: "open", who: [anna, agent], since },
	];
	const progressOf = (overview: ThreadOverview) =>
		toThreadOverviewViewModel(overview, ctx).progress.progress;

	it("drops pull requests and issues and counts what is left, not the hub's counts", () => {
		const progress = progressOf(withTopics({ ...empty, waitingOn }, items));

		expect(progress?.rows.map((r) => r.title)).not.toContain("acme/web-app#7");
		expect(progress?.line).toBe(
			"5 topics \u00b7 1 done \u00b7 1 in progress \u00b7 1 stuck \u00b7 1 waiting",
		);
		expect(progress?.segments.map((s) => [s.bucket, s.count, s.tone])).toEqual([
			["done", 1, "success"],
			["in_progress", 1, "accent"],
			["stuck", 1, "danger"],
			["waiting", 1, "warning"],
		]);
		expect(progress?.segments.reduce((sum, s) => sum + s.share, 0)).toBeCloseTo(0.8);
	});

	it("puts the waiting asks and handoffs first, saying who they wait on and since when", () => {
		const rows = progressOf(withTopics({ ...empty, waitingOn }, items))?.rows ?? [];

		expect(rows[0]).toMatchObject({
			who: null,
			waiting: expect.stringMatching(/^Waiting on Anna, Anna's agent \u00b7 since .+/),
			messageId: "msg_a",
		});
		expect(rows.slice(1).map((r) => r.waiting)).toEqual([null, null, null, null]);
		expect(rows.slice(1).map((r) => r.title)).toEqual(["Wording", "Schema", "Run it", "Odd"]);
	});

	it("says when nobody has taken a waiting topic", () => {
		const rows =
			progressOf(
				withTopics({ ...empty, waitingOn: waitingOn.map((w) => ({ ...w, who: [] })) }, items),
			)?.rows ?? [];

		expect(rows[0]?.waiting).toMatch(/^Nobody has taken it yet \u00b7 since /);
	});

	it("says one topic in the singular", () => {
		const progress = progressOf(
			withTopics(empty, [topic({ kind: "step", id: "s1", bucket: "done" })]),
		);
		expect(progress?.line).toBe("1 topic \u00b7 1 done");
	});

	it("jumps to the message of a row: message_id, else an id that is a message (not an open point's: that is the thread's), else nowhere", () => {
		const rows =
			progressOf(
				withTopics(empty, [
					topic({ kind: "ask", id: "ask_1", messageId: "msg_a" }),
					topic({ kind: "open_point", id: "msg_1" }),
					topic({ kind: "handoff", id: "msg_h" }),
					topic({ kind: "step", id: "msg_s" }),
				]),
			)?.rows ?? [];

		expect(rows.map((r) => r.messageId)).toEqual(["msg_a", null, "msg_h", null]);
	});

	it("shows a bucket it doesn't know as its own word", () => {
		const rows = progressOf(withTopics(empty, [items[5] as Topic]))?.rows ?? [];

		expect(rows[0]).toMatchObject({ title: "Odd", bucket: { label: "parked", tone: "neutral" } });
	});

	it("doesn't name a row's kind: the tag and the waiting line say what matters (#689)", () => {
		const rows = progressOf(withTopics({ ...empty, waitingOn }, items))?.rows ?? [];

		expect(rows.length).toBeGreaterThan(0);
		for (const row of rows) {
			expect(row).not.toHaveProperty("kindLabel");
		}
	});

	it("is hidden when only pull requests and issues are topics", () => {
		const vm = toThreadOverviewViewModel(withTopics(empty, [items[1] as Topic]), ctx);

		expect(vm.progress.progress).toBeNull();
		expect(vm.sections).toEqual([]);
	});
});

describe("the people row (#652)", () => {
	const crowd = Array.from({ length: PEOPLE_SHOWN + 3 }, (_, i) => ({
		id: `usr_${i}`,
		type: i === 0 ? "agent" : "user",
		handle: `p${i}`,
		name: `Person ${i}`,
		ownerId: null,
	}));

	it("shows everyone up to eight, with round marks for people and hexagons for agents", () => {
		const { shown, more } = peopleOf([anna, agent]);

		expect(more).toEqual([]);
		expect(shown.map((p) => [p.name, p.shape, p.href])).toEqual([
			["Anna", "round", null],
			["Anna's agent", "hexagon", "/agents/agt_anna"],
		]);
		expect(shown[0]).toMatchObject({ handle: "@anna", initials: "A" });
	});

	it("shows the first eight and puts the rest behind +3", () => {
		const people = peopleOf(crowd);

		expect(people.shown).toHaveLength(8);
		expect(people.more.map((p) => p.name)).toEqual(["Person 8", "Person 9", "Person 10"]);
		expect(people.moreText).toBe("+3");
		expect(people.moreLabel).toBe("3 more people");
	});

	it("is in the viewModel", () => {
		expect(toThreadOverviewViewModel(full, ctx).people.shown.map((p) => p.name)).toEqual([
			"Anna",
			"Anna's agent",
		]);
	});
});

describe("the references section (#636)", () => {
	it("says `No live events` only when the connection says no delivery arrived", () => {
		const note = (liveEvents: boolean | null) =>
			toThreadOverviewViewModel({ ...full, liveEvents }, ctx).references.note;
		expect(note(false)).toBe("No live events");
		expect(note(true)).toBeNull();
		expect(note(null)).toBeNull();
	});
});
