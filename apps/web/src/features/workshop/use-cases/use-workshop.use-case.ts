import { useMemo } from "react";
import { contextOf } from "@/core/actions/action";
import { useInjected } from "@/core/di/use-injected";
import { translate } from "@/core/i18n/translate";
import { ActionServiceToken } from "@/core/services/action.service";
import { type AgentActivity, toActivityIndicator } from "@/features/activity";
import type { AnswerLineViewModel } from "@/features/asks";
import {
	peopleOf,
	type ThreadOverview,
	toThreadOverviewViewModel,
} from "@/features/thread-overview";
import { referenceTagSpecimens } from "../services/reference-tag-samples.mapper";

/** Sample data for the component workshop: the options, rows and notices the specimens are drawn with. */
export function useWorkshop() {
	const actions = useInjected(ActionServiceToken);
	// One agent in each state the thread's indicator knows, with a turn that began just now.
	const activity = useMemo(() => {
		// A turn that "began" an hour from now reads "0s" however long the page stays open, and one verb doesn't rotate:
		// the specimens, and their screenshots, stay the same.
		const since = new Date(Date.now() + 3_600_000).toISOString();
		const anna: AgentActivity = {
			agentId: "agt_anna",
			handle: "anna/agent",
			name: translate("workshop.sample.agent"),
			ownerName: translate("workshop.sample.owner"),
			state: "queued",
			runnerOffline: false,
			askId: null,
			since,
			queuedCount: 0,
			queuedMessageIds: [],
		};
		const now = Date.now();
		const mine = new Set(["msg_mine"]);
		const states: readonly Partial<AgentActivity>[] = [
			{ state: "queued" },
			{ state: "queued", runnerOffline: true },
			{ state: "needs_approval", askId: "ask_sample" },
			{ state: "starting" },
			{ state: "queued", since: new Date(now - 5 * 60_000).toISOString() },
			{ state: "working" },
			{ state: "working", queuedCount: 1, queuedMessageIds: ["msg_mine"] },
			{ state: "working", queuedCount: 1, queuedMessageIds: ["msg_other"] },
			{ state: "working", queuedCount: 3, queuedMessageIds: ["msg_a", "msg_mine", "msg_b"] },
			{ state: "waiting" },
			{ state: "failed" },
		];
		const many = ["a", "b", "c", "d", "e"].map((id) => ({
			...anna,
			agentId: `agt_${id}`,
			state: "waiting" as const,
		}));
		return {
			lines: states
				.flatMap(
					(state) =>
						toActivityIndicator([{ ...anna, ...state }], { myMessageIds: mine, now }).lines,
				)
				.map((line) =>
					line.kind === "working"
						? { ...line, verbs: [translate("indicator.verbs.pondering")] }
						: line,
				),
			more: toActivityIndicator(many),
		};
	}, []);
	// The thread panel's sections (#390): everything there is to say, nothing yet, still loading and failed.
	const panel = useMemo(() => {
		const anna = {
			id: "usr_anna",
			type: "user",
			handle: "anna",
			name: translate("workshop.sample.person"),
			ownerId: null,
		};
		const agent = {
			id: "agt_anna",
			type: "agent",
			handle: "anna/agent",
			name: translate("workshop.sample.agent"),
			ownerId: "usr_anna",
		};
		const at = "2026-12-01T10:30:00Z";
		// More people than the avatar row shows: the rest is behind `+3`.
		const crowd = Array.from({ length: 9 }, (_, i) => ({
			id: `usr_guest_${i}`,
			type: i % 3 === 0 ? "agent" : "user",
			handle: `guest${i}`,
			name: `${translate("workshop.sample.person")} ${i + 1}`,
			ownerId: null,
		}));
		const full: ThreadOverview = {
			threadId: "msg_sample",
			state: "open",
			agents: [
				{
					agentId: agent.id,
					handle: agent.handle,
					name: agent.name,
					ownerName: anna.name,
					state: "working",
					runnerOffline: false,
					askId: null,
					since: at,
					queuedCount: 2,
					queuedMessageIds: ["msg_a", "msg_b"],
				},
			],
			waitingOn: [
				{
					kind: "ask",
					id: "ask_1",
					title: translate("workshop.sample.question"),
					state: "open",
					who: [anna],
					since: at,
				},
				{
					kind: "handoff",
					id: "hnd_1",
					title: translate("workshop.sample.rowOne"),
					state: "open",
					who: [],
					since: at,
				},
			],
			liveEvents: false,
			references: [
				{
					kind: "pull_request",
					repo: "acme/web-app",
					number: 12,
					url: "https://github.com/acme/web-app/pull/12",
					label: "acme/web-app#12",
					title: translate("workshop.sample.rowThree"),
					state: "open",
					source: "webhook",
					author: "anna",
					reviewers: ["bob"],
					withheld: [],
					linkedBy: "message",
					provider: null,
					status: null,
					stateType: null,
					assignee: null,
					priority: null,
					ci: null,
				},
				{
					kind: "either",
					repo: "acme/web-app",
					number: 7,
					url: "https://github.com/acme/web-app/issues/7",
					label: "acme/web-app#7",
					title: null,
					state: "unknown",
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
			participants: [anna, agent, ...crowd],
			subAgents: [],
			overview: {
				status: "running",
				goal: "Show where the thread stands",
			},
			topics: {
				counts: { total: 4, done: 1, inProgress: 1, notStarted: 0, stuck: 0, waiting: 2 },
				items: [
					{
						kind: "open_point",
						title: "Wording",
						bucket: "in_progress",
						state: "in_progress",
						who: [anna],
						id: "msg_sample_thread",
						messageId: null,
					},
					{
						kind: "ask",
						title: translate("workshop.sample.question"),
						bucket: "waiting",
						state: "open",
						who: [anna],
						id: "ask_1",
						messageId: "msg_sample",
					},
					{
						kind: "handoff",
						title: translate("workshop.sample.rowOne"),
						bucket: "waiting",
						state: "open",
						who: [],
						id: "hnd_1",
						messageId: null,
					},
					{
						kind: "reference",
						title: "acme/web-app#12",
						bucket: "done",
						state: "merged",
						who: [],
						id: "msg_sample",
						messageId: null,
					},
				],
			},
		};
		const empty: ThreadOverview = {
			...full,
			agents: [],
			waitingOn: [],
			liveEvents: null,
			references: [],
			participants: [],
			overview: {
				...full.overview,
				status: "idle",
				goal: "",
			},
			topics: {
				counts: { total: 0, done: 0, inProgress: 0, notStarted: 0, stuck: 0, waiting: 0 },
				items: [],
			},
		};
		const context = {
			folded: [],
			myMessageIds: new Set(["msg_a"]),
			canAddSomeone: true,
			myUserId: anna.id,
			now: Date.parse(at),
		};
		const model = (
			overview: ThreadOverview | undefined,
			load: "ready" | "loading" | "failed",
			folded: string[] = [],
		) => toThreadOverviewViewModel(overview, { ...context, folded, load });
		// A long Progress: the section that scrolls inside while every other header stays on screen (#549).
		const longTopics = Array.from({ length: 60 }, (_, i) => ({
			kind: "step",
			title: `${translate("workshop.sample.rowOne")} ${i + 1}`,
			bucket: i < 20 ? "done" : i < 40 ? "in_progress" : "not_started",
			state: "open",
			who: [],
			id: `step_${i}`,
			messageId: null,
		}));
		const long: ThreadOverview = {
			...full,
			topics: {
				counts: { total: 60, done: 20, inProgress: 20, notStarted: 20, stuck: 0, waiting: 0 },
				items: longTopics,
			},
		};
		const [firstAgent] = full.agents;
		const withAgent = (state: "queued" | "failed", since: string): ThreadOverview => ({
			...full,
			agents: firstAgent ? [{ ...firstAgent, state, since }] : [],
		});
		const foldKeys = (...ids: string[]) => ids.map((id) => `overview.${id}`);
		const allIds = ["progress", "references"];
		return {
			states: [
				{ key: "full", label: translate("workshop.panel.full"), viewModel: model(full, "ready") },
				{
					key: "folded",
					label: translate("workshop.panel.folded"),
					viewModel: model(full, "ready", foldKeys("progress")),
				},
				{
					key: "stalled",
					label: translate("workshop.panel.stalled"),
					viewModel: model(withAgent("queued", "2026-12-01T09:00:00Z"), "ready"),
				},
				{
					key: "failed",
					label: translate("workshop.panel.agentFailed"),
					viewModel: model(withAgent("failed", at), "ready"),
				},
				{
					key: "empty",
					label: translate("workshop.panel.empty"),
					viewModel: model(empty, "ready"),
				},
				{
					key: "loading",
					label: translate("workshop.panel.loading"),
					viewModel: model(undefined, "loading"),
				},
				{
					key: "failed",
					label: translate("workshop.panel.failed"),
					viewModel: model(undefined, "failed"),
				},
			],
			segments: model(full, "ready"),
			people: peopleOf([anna, agent, ...crowd]),
			fewPeople: peopleOf([anna, agent]),
			// The "fixed head plus scrolling folds" pattern (#549) in its four states.
			foldStack: [
				{
					key: "allFolded",
					label: translate("workshop.foldStack.allFolded"),
					viewModel: model(full, "ready", foldKeys(...allIds)),
				},
				{
					key: "oneLong",
					label: translate("workshop.foldStack.oneLong"),
					viewModel: model(long, "ready", foldKeys(...allIds.slice(1))),
				},
				{
					key: "several",
					label: translate("workshop.foldStack.several"),
					viewModel: model(long, "ready"),
				},
				{
					key: "empty",
					label: translate("workshop.foldStack.empty"),
					viewModel: model(empty, "ready"),
				},
			],
		};
	}, []);
	// The answer line (#387): an answer to a question, by reply, and to a deleted question.
	const answers = useMemo((): readonly AnswerLineViewModel[] => {
		const question = translate("workshop.sample.question");
		return [
			{
				mode: "line",
				question,
				label: translate("workshop.sample.answer"),
				note: null,
				path: "/workshop",
			},
			{
				mode: "reply",
				question,
				label: translate("workshop.sample.answer"),
				note: null,
				path: "/workshop",
			},
			{
				mode: "line",
				question: "",
				label: translate("workshop.sample.answer"),
				note: null,
				path: "",
			},
		];
	}, []);
	const referenceTags = referenceTagSpecimens();
	return {
		viewModel: {
			activity,
			panel,
			answers,
			referenceTags,
			options: [
				{ value: "gala", label: translate("workshop.sample.optionOne") },
				{ value: "fuji", label: translate("workshop.sample.optionTwo") },
				{ value: "pink", label: translate("workshop.sample.optionThree") },
			],
			units: ["1", "2", "3", "4", "5", "6", "7", "8"],
			rows: [
				{
					id: "r1",
					title: translate("workshop.sample.rowOne"),
					subtitle: translate("workshop.sample.rowSubtitle"),
				},
				{
					id: "r2",
					title: translate("workshop.sample.rowTwo"),
					subtitle: translate("workshop.sample.rowSubtitle"),
				},
				{
					id: "r3",
					title: translate("workshop.sample.rowThree"),
					subtitle: translate("workshop.sample.rowSubtitle"),
				},
			],
		},
		handlers: {
			onOpenCommandView: (view: string) =>
				void actions.runById("commandCentre.open", contextOf({ view })),
		},
	};
}
