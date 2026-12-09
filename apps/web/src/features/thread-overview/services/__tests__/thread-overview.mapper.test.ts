import { describe, expect, it } from "vitest";
import { ACTIVITY_MAX, type ThreadOverview } from "../../types/overview.types";
import {
	activityRow,
	foldKeyOf,
	type OverviewContext,
	referenceRow,
	threadStatusOf,
	toThreadOverviewViewModel,
	waitingRow,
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
	participants: [],
	status: null,
	topics: {
		counts: { total: 0, done: 0, inProgress: 0, notStarted: 0, stuck: 0, waiting: 0 },
		items: [],
	},
	activity: { items: [], more: false },
};

const ctx: OverviewContext = {
	load: "ready",
	folded: [],
	activityLimit: 20,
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
		},
	],
	participants: [anna, agent],
	activity: {
		items: [
			{
				type: "reference_linked",
				at: "2026-12-01T10:40:00Z",
				actor: null,
				subjectId: "msg_9",
				title: "acme/web-app#12",
				state: null,
			},
		],
		more: true,
	},
};

describe("toThreadOverviewViewModel", () => {
	it("says what is missing in every section of an empty thread, and has no activity to show more of", () => {
		const vm = toThreadOverviewViewModel(empty, ctx);

		expect(vm.status).toBe("ready");
		expect(vm.agents).toMatchObject({ rows: [], empty: "No agent is working on this thread." });
		expect(vm.decisions).toMatchObject({
			card: null,
			empty: "The thread's status card fills this: what was decided and what is still open.",
		});
		expect(vm.waiting.empty).toBe("Nothing is waiting on anyone.");
		expect(vm.references.empty).toBe("No pull requests or issues yet.");
		expect(vm.participants.empty).toBe("Nobody has written here yet.");
		expect(vm.activity).toMatchObject({ empty: "Nothing has happened here yet.", showMore: null });
	});

	it("fills every section from a busy thread, in the order the panel shows them", () => {
		const vm = toThreadOverviewViewModel(full, ctx);

		expect(vm.agents.empty).toBeNull();
		expect(vm.agents.rows).toEqual([
			{
				id: "agt_anna",
				kind: "working",
				text: "Anna's agent is working…",
				note: null,
				queued: "· your message is next",
				copyTail: null,
			},
		]);
		expect(vm.waiting.rows).toHaveLength(1);
		expect(vm.references.rows[0]?.state).toEqual({ label: "Merged", tone: "accent" });
		expect(vm.participants.rows.map((row) => row.name)).toEqual(["Anna", "Anna's agent"]);
		expect(vm.activity.rows).toHaveLength(1);
		expect(vm.activity.showMore).toBe("Show more");
		expect([
			vm.progress.id,
			vm.decisions.id,
			vm.agents.id,
			vm.waiting.id,
			vm.references.id,
			vm.participants.id,
			vm.activity.id,
		]).toEqual([
			"progress",
			"decisions",
			"agents",
			"waiting",
			"references",
			"participants",
			"activity",
		]);
	});

	it("offers the terminal command only on my own agent's open session in the thread", () => {
		const tails = {
			ofSession: () => null,
			ofThread: (threadId: string, agentId: string) =>
				threadId === "msg_1" && agentId === "agt_anna"
					? { sessionId: "ses_1", runnerName: "anna-mbp" }
					: null,
		};
		const mine = toThreadOverviewViewModel(full, { ...ctx, threadId: "msg_1", tails });
		expect(mine.agents.rows[0]?.copyTail).toEqual({ sessionId: "ses_1", runnerName: "anna-mbp" });
		const other = toThreadOverviewViewModel(full, { ...ctx, threadId: "msg_2", tails });
		expect(other.agents.rows[0]?.copyTail).toBeNull();
	});

	it("reads an agent's state the way the working line does (a wake nobody picked up, someone else's queue)", () => {
		const base = full.agents[0];
		if (!base) {
			throw new Error("sample");
		}
		const stalled = toThreadOverviewViewModel(
			{ ...full, agents: [{ ...base, state: "queued", queuedCount: 0, queuedMessageIds: [] }] },
			{ ...ctx, now: Date.parse("2026-12-01T10:10:00Z") },
		);
		expect(stalled.agents.rows[0]).toMatchObject({
			kind: "stalled",
			text: "No runner has picked this up yet · 5 min",
		});
		const others = toThreadOverviewViewModel(
			{ ...full, agents: [{ ...base, queuedCount: 3, queuedMessageIds: ["a", "b", "c"] }] },
			ctx,
		);
		expect(others.agents.rows[0]?.queued).toBe("· 3 messages waiting");
		const failed = toThreadOverviewViewModel(
			{ ...full, agents: [{ ...base, state: "failed" }] },
			ctx,
		);
		expect(failed.agents.rows[0]).toMatchObject({
			kind: "failed",
			text: "Anna's agent couldn't finish.",
		});
	});

	it("offers more activity only while the hub has more and the API may be asked for it", () => {
		expect(toThreadOverviewViewModel(full, { ...ctx, activityLimit: 40 }).activity.showMore).toBe(
			"Show more",
		);
		expect(
			toThreadOverviewViewModel(full, { ...ctx, activityLimit: ACTIVITY_MAX }).activity.showMore,
		).toBeNull();
		expect(
			toThreadOverviewViewModel({ ...full, activity: { ...full.activity, more: false } }, ctx)
				.activity.showMore,
		).toBeNull();
	});

	it("marks the sections the person folded, by the key the fold is remembered under", () => {
		const vm = toThreadOverviewViewModel(full, { ...ctx, folded: [foldKeyOf("waiting")] });

		expect(vm.waiting).toMatchObject({ folded: true, foldKey: "thread-panel.waiting" });
		expect(vm.agents.folded).toBe(false);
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

describe("waitingRow", () => {
	const item = full.waitingOn[0];
	if (!item) {
		throw new Error("sample");
	}

	it("names who it waits on", () => {
		expect(waitingRow(item)).toMatchObject({
			id: "ask_1",
			kindLabel: "Ask",
			title: "May I merge #12?",
		});
		expect(waitingRow(item).meta).toContain("Waiting on Anna · since ");
		expect(waitingRow({ ...item, who: [anna, agent] }).meta).toContain(
			"Waiting on Anna, Anna's agent",
		);
	});

	it("says when nobody has taken it, and keeps a kind it doesn't know", () => {
		expect(waitingRow({ ...item, kind: "handoff", who: [] }).meta).toContain(
			"Nobody has taken it yet",
		);
		expect(waitingRow({ ...item, kind: "review" }).kindLabel).toBe("review");
	});
});

describe("referenceRow", () => {
	const ref = full.references[0];
	if (!ref) {
		throw new Error("sample");
	}

	it.each([
		["open", "Open", "success"],
		["draft", "Draft", "neutral"],
		["merged", "Merged", "accent"],
		["closed", "Closed", "danger"],
	])("shows a %s item as %s", (state, label, tone) => {
		expect(referenceRow({ ...ref, state }).state).toEqual({ label, tone });
	});

	it("says the state is unknown, for `unknown` and for a state a newer hub adds", () => {
		expect(referenceRow({ ...ref, state: "unknown", title: null }).state.label).toBe(
			"State unknown",
		);
		expect(referenceRow({ ...ref, state: "queued" }).state).toEqual({
			label: "State unknown",
			tone: "neutral",
		});
	});

	it("names its kind, the title the card gave, and links to the page", () => {
		expect(referenceRow(ref)).toMatchObject({
			label: "acme/web-app#12",
			title: "Retry migration",
			kindLabel: "Pull request",
			url: "https://github.com/acme/web-app/pull/12",
		});
		expect(referenceRow({ ...ref, kind: "either", title: null })).toMatchObject({
			kindLabel: "Pull request or issue",
			title: null,
		});
	});
});

describe("activityRow", () => {
	const entry = {
		type: "ask_asked",
		at: "2026-12-01T10:30:00Z",
		actor: anna,
		subjectId: "ask_1",
		title: "May I merge?",
		state: null,
	};

	it.each([
		[{}, "Anna asked: May I merge?"],
		[{ type: "ask_answered" }, "Anna answered: May I merge?"],
		[{ type: "handoff_requested", title: "review" }, "Anna asked for a handoff: review"],
		[{ type: "handoff_updated", state: "working", title: "review" }, "Handoff working: review"],
		[{ type: "reference_linked", title: "acme/web-app#12" }, "acme/web-app#12 was linked"],
		[{ type: "agent_state", title: "working", state: "working" }, "Anna is working"],
		[{ type: "thread_closed", title: "" }, "Anna closed the thread"],
		[{ actor: null }, "Someone asked: May I merge?"],
	])("says %j as a sentence", (over, text) => {
		expect(activityRow({ ...entry, ...over }).text).toBe(text);
	});

	it("shows what a newer hub adds in its own words", () => {
		expect(activityRow({ ...entry, type: "thread_pinned", title: "Pinned" }).text).toBe("Pinned");
	});

	it("can jump to the message of a linked item, and of nothing else", () => {
		expect(activityRow({ ...entry, type: "reference_linked", subjectId: "msg_9" }).messageId).toBe(
			"msg_9",
		);
		expect(activityRow(entry).messageId).toBeNull();
	});
});

describe("the Decisions", () => {
	const status = {
		messageId: "msg_status",
		title: "Panel work",
		state: "blocked",
		goal: "Show where the thread stands",
		decisions: [
			{ text: "Reuse the jump action", messageId: "msg_5" },
			{ text: "No editor", messageId: null },
		],
		openPoints: [
			{ text: "Wording", state: "in_progress", owner: "Anna" },
			{ text: "Colours", state: "stuck", owner: null },
			{ text: "From the future", state: "paused", owner: null },
		],
		updatedAt: "2026-12-01T08:06:00Z",
	};

	it("shows decisions with their jumps, and points with state and owner", () => {
		const { decisions } = toThreadOverviewViewModel({ ...empty, status }, ctx);

		expect(decisions.empty).toBeNull();
		expect(decisions.card).toEqual({
			messageId: "msg_status",
			decisions: [
				{ key: "0/Reuse the jump action", text: "Reuse the jump action", messageId: "msg_5" },
				{ key: "1/No editor", text: "No editor", messageId: null },
			],
			openPoints: [
				{
					key: "0/Wording",
					text: "Wording",
					state: { label: "In progress", tone: "accent" },
					owner: "Anna has it",
				},
				{
					key: "1/Colours",
					text: "Colours",
					state: { label: "Stuck", tone: "danger" },
					owner: null,
				},
				{
					key: "2/From the future",
					text: "From the future",
					state: { label: "Open", tone: "neutral" },
					owner: null,
				},
			],
			updated: expect.stringMatching(/2 hours ago/),
		});
	});

	it("says what is missing for a card that decided nothing", () => {
		const { decisions } = toThreadOverviewViewModel(
			{ ...empty, status: { ...status, decisions: [], openPoints: [] } },
			ctx,
		);

		expect(decisions.card).toBeNull();
		expect(decisions.empty).not.toBeNull();
	});
});

describe("the Summary (#549)", () => {
	const working = { ...full.agents[0], state: "working" } as ThreadOverview["agents"][number];
	const asked = full.waitingOn;

	it("says what is missing in each of its four items for a bare thread", () => {
		const { summary } = toThreadOverviewViewModel(empty, ctx);

		expect(summary.title).toEqual({ text: null, empty: "No title yet" });
		expect(summary.agents).toMatchObject({
			text: null,
			empty: "No agents yet",
			total: 0,
			working: 0,
		});
		expect(summary.goal).toEqual({ text: null, empty: "No goal yet: the agent sets it" });
		expect(summary.status).toMatchObject({ id: "idle", label: "Idle", icon: "idle" });
	});

	it("shows the thread's title and goal, and how many agents there are and how many work", () => {
		const idleAgent = { ...working, agentId: "agt_bob", state: "waiting" as const };
		const { summary } = toThreadOverviewViewModel(
			{
				...empty,
				agents: [working, idleAgent],
				status: {
					messageId: "m",
					title: "Card title",
					state: "working",
					goal: "Ship it",
					decisions: [],
					openPoints: [],
					updatedAt: "2026-12-01T08:06:00Z",
				},
			},
			{ ...ctx, title: "Plan for #549" },
		);

		expect(summary.title.text).toBe("Plan for #549");
		expect(summary.goal.text).toBe("Ship it");
		expect(summary.agents).toMatchObject({ text: "2 agents · 1 working", total: 2, working: 1 });
		expect(summary.status).toMatchObject({ id: "running", tone: "accent" });
	});

	it("says one agent in the singular", () => {
		const { summary } = toThreadOverviewViewModel({ ...empty, agents: [working] }, ctx);

		expect(summary.agents.text).toBe("1 agent · 1 working");
	});

	it.each([
		["a closed thread", { state: "closed" }, "done"],
		["an archived thread", { state: "archived" }, "done"],
		["a card that says done", { status: card("done") }, "done"],
		["a card that says blocked", { status: card("blocked") }, "blocked"],
		["a card that says failed", { status: card("failed") }, "blocked"],
		["something waiting on someone", { waitingOn: asked }, "waiting"],
		["an agent at work", { agents: [working] }, "running"],
		["nothing going on", {}, "idle"],
	] as const)("reads %s as %s", (_name, over, expected) => {
		expect(threadStatusOf({ ...empty, ...over } as ThreadOverview)).toBe(expected);
	});

	it("is running while an agent works, even with an ask open", () => {
		expect(threadStatusOf({ ...empty, waitingOn: asked, agents: [working] })).toBe("running");
	});

	it("is blocked before it is waiting, and done before it is blocked", () => {
		expect(
			threadStatusOf({ ...empty, waitingOn: asked, status: card("blocked") } as ThreadOverview),
		).toBe("blocked");
		expect(
			threadStatusOf({ ...empty, state: "closed", status: card("blocked") } as ThreadOverview),
		).toBe("done");
	});

	it("gives every status an icon as well as a tone, so colour is never alone", () => {
		const icons = (["running", "waiting", "blocked", "done", "idle"] as const).map((id) => {
			const state = {
				running: { agents: [working] },
				waiting: { waitingOn: asked },
				blocked: { status: card("blocked") },
				done: { state: "closed" },
				idle: {},
			}[id];
			return toThreadOverviewViewModel({ ...empty, ...state } as ThreadOverview, ctx).summary.status
				.icon;
		});

		expect(new Set(icons).size).toBe(5);
	});
});

function card(state: string): NonNullable<ThreadOverview["status"]> {
	return {
		messageId: "m",
		title: "t",
		state,
		goal: null,
		decisions: [],
		openPoints: [],
		updatedAt: "2026-12-01T08:06:00Z",
	};
}

describe("progress (#278)", () => {
	const who = [anna];
	const topics = {
		counts: { total: 7, done: 3, inProgress: 1, notStarted: 0, stuck: 1, waiting: 2 },
		items: [
			{
				kind: "ask",
				title: "Merge?",
				bucket: "waiting",
				state: "open",
				who,
				id: "ask_1",
				messageId: "msg_a",
			},
			{
				kind: "open_point",
				title: "Wording",
				bucket: "in_progress",
				state: "in_progress",
				who: [],
				id: "msg_status",
				messageId: null,
			},
			{
				kind: "handoff",
				title: "Run it",
				bucket: "stuck",
				state: "failed",
				who: [],
				id: "hnd_1",
				messageId: null,
			},
			{
				kind: "mystery",
				title: "Odd",
				bucket: "parked",
				state: "?",
				who: [],
				id: "x_1",
				messageId: null,
			},
		],
	};

	it("says the counts without the empty buckets, and sizes the bar by them", () => {
		const { progress } = toThreadOverviewViewModel({ ...empty, topics }, ctx);

		expect(progress.empty).toBeNull();
		expect(progress.progress?.line).toBe("7 topics · 3 done · 1 in progress · 1 stuck · 2 waiting");
		expect(progress.progress?.segments.map((s) => [s.bucket, s.count, s.tone])).toEqual([
			["done", 3, "success"],
			["in_progress", 1, "accent"],
			["stuck", 1, "danger"],
			["waiting", 2, "warning"],
		]);
	});

	it("says one topic in the singular", () => {
		const { progress } = toThreadOverviewViewModel(
			{
				...empty,
				topics: {
					counts: { ...topics.counts, total: 1, done: 1, inProgress: 0, stuck: 0, waiting: 0 },
					items: [topics.items[0] as never],
				},
			},
			ctx,
		);
		expect(progress.progress?.line).toBe("1 topic · 1 done");
	});

	it("jumps to the message of a row: message_id, else an id that is a message, else nowhere", () => {
		const rows = toThreadOverviewViewModel({ ...empty, topics }, ctx).progress.progress?.rows ?? [];

		expect(rows.map((r) => r.messageId)).toEqual(["msg_a", "msg_status", null, null]);
		expect(rows[0]).toMatchObject({
			kindLabel: "Ask",
			who: "Anna",
			bucket: { label: "Waiting", tone: "warning" },
		});
	});

	it("shows a kind or bucket it doesn't know as its own word", () => {
		const rows = toThreadOverviewViewModel({ ...empty, topics }, ctx).progress.progress?.rows ?? [];

		expect(rows[3]).toMatchObject({
			kindLabel: "mystery",
			bucket: { label: "parked", tone: "neutral" },
		});
	});

	it("says one line when there are no topics", () => {
		const { progress } = toThreadOverviewViewModel(empty, ctx);

		expect(progress.progress).toBeNull();
		expect(progress.empty).toContain("No topics yet");
	});
});
