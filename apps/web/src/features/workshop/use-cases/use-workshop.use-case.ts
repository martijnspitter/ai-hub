import { useMemo } from "react";
import { translate } from "@/core/i18n/translate";
import { type AgentActivity, toActivityIndicator } from "@/features/activity";
import type { AnswerLineViewModel } from "@/features/chat";

/** Sample data for the component workshop: the options, rows and notices the specimens are drawn with. */
export function useWorkshop() {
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
	// The answer line (#387): an answer to a question, by reply, and to a deleted question.
	const answers = useMemo((): readonly AnswerLineViewModel[] => {
		const question = translate("workshop.sample.question");
		return [
			{ mode: "line", question, label: translate("workshop.sample.answer"), path: "/workshop" },
			{ mode: "reply", question, label: translate("workshop.sample.answer"), path: "/workshop" },
			{ mode: "line", question: "", label: translate("workshop.sample.answer"), path: "" },
		];
	}, []);
	return {
		viewModel: {
			activity,
			answers,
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
		handlers: {},
	};
}
