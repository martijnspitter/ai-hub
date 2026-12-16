import type { TranslationKey } from "@/core/i18n/translate";
import { translate } from "@/core/i18n/translate";
import { paths } from "@/shared/lib/paths";
import type {
	AgentProof,
	AgentStepViewModel,
	AllSetViewModel,
	MachineProof,
	MachineStepViewModel,
	OnboardingProof,
	ProofCheck,
	ProofCheckViewModel,
	ProofFactViewModel,
	ProofStepFrameViewModel,
	ProofStepState,
	ProofViewModel,
	StallReason,
	TestProof,
	TestStage,
	TestStageState,
	TestStageViewModel,
	TestStallViewModel,
	TestStepViewModel,
} from "../types/proof.types";

/** What the page knows about the test message that the hub doesn't: what is typed and how sending went. */
export interface ProofContext {
	readonly now: number;
	/** What the person typed in the test message's field, or null: the hub's suggestion. */
	readonly draft: string | null;
	readonly send: "idle" | "pending" | "failed";
}

const minute = 60_000;
const hour = 60 * minute;
const day = 24 * hour;

/** "just now", "2 min ago", "3 h ago", "2 d ago". */
export function agoOf(at: string, now: number): string {
	const elapsed = Math.max(0, now - Date.parse(at));
	if (elapsed < minute) {
		return translate("onboarding.ago.now");
	}
	if (elapsed < hour) {
		return translate("onboarding.ago.minutes", { n: Math.floor(elapsed / minute) });
	}
	if (elapsed < day) {
		return translate("onboarding.ago.hours", { n: Math.floor(elapsed / hour) });
	}
	return translate("onboarding.ago.days", { n: Math.floor(elapsed / day) });
}

const stateStatus: Readonly<Record<ProofStepState, TranslationKey>> = {
	done: "onboarding.proof.status.done",
	todo: "onboarding.proof.status.todo",
	problem: "onboarding.proof.status.problem",
};

function frame(
	key: string,
	label: TranslationKey,
	hint: TranslationKey,
	state: ProofStepState,
): ProofStepFrameViewModel {
	return {
		key,
		label: translate(label),
		hint: translate(hint),
		state,
		status: translate(stateStatus[state]),
	};
}

function factSrLabel(label: string, ok: boolean): string {
	return translate("onboarding.proof.sr", {
		label,
		status: translate(ok ? "onboarding.proof.passing" : "onboarding.proof.failing"),
	});
}

function factOf(key: string, label: string, ok: boolean): ProofFactViewModel {
	return { key, label, ok, srLabel: factSrLabel(label, ok) };
}

function machineStep(machine: MachineProof): MachineStepViewModel {
	return {
		...frame(
			"machine",
			"onboarding.proof.machine.label",
			"onboarding.proof.machine.hint",
			machine.done ? "done" : "todo",
		),
		command: machine.done ? null : machine.installCommand,
		fromSource: !machine.done && machine.installCommand === null,
		facts: [
			factOf("cli", translate("onboarding.proof.machine.cli"), machine.cliSignedIn),
			factOf("runner", translate("onboarding.proof.machine.runner"), machine.runnerRegistered),
		],
	};
}

// The checks' keys are the daemon's (an open set): one this app doesn't know shows as it is.
const checkLabels: Readonly<Record<string, TranslationKey>> = {
	versions: "onboarding.proof.check.versions",
	harness: "onboarding.proof.check.harness",
	skill: "onboarding.proof.check.skill",
	daemon: "onboarding.proof.check.daemon",
};

function checkViewModel(check: ProofCheck): ProofCheckViewModel {
	const label = checkLabels[check.key];
	return {
		...factOf(check.key, label ? translate(label) : check.key, check.ok),
		detail: check.detail,
		fix: check.ok ? null : check.fix,
	};
}

const presenceLabels = {
	online: "onboarding.proof.presence.online",
	offline: "onboarding.proof.presence.offline",
	never_seen: "onboarding.proof.presence.neverSeen",
} as const satisfies Record<AgentProof["presence"], TranslationKey>;

const presenceTones = {
	online: "success",
	offline: "danger",
	never_seen: "neutral",
} as const satisfies Record<AgentProof["presence"], AgentStepViewModel["presenceTone"]>;

function agentStep(agent: AgentProof, now: number): AgentStepViewModel {
	// A runner that is registered but not well is a ✗ (it worked, or should have); no runner yet is only still to do.
	const state: ProofStepState = agent.done ? "done" : agent.runner ? "problem" : "todo";
	const where = [agent.runner?.name, agent.harness].filter(Boolean).join(" · ");
	return {
		...frame("agent", "onboarding.proof.agent.label", "onboarding.proof.agent.hint", state),
		presence: translate(presenceLabels[agent.presence]),
		presenceTone: presenceTones[agent.presence],
		lastSeen: agent.lastSeenAt
			? translate("onboarding.proof.lastSeen", { ago: agoOf(agent.lastSeenAt, now) })
			: null,
		where: where || null,
		checks: agent.checks.map(checkViewModel),
	};
}

const stageOrder: readonly Exclude<TestStage, "not_started">[] = [
	"waiting_for_machine",
	"picked_up",
	"working",
	"answered",
];

const stageStatus: Readonly<Record<TestStageState, TranslationKey>> = {
	done: "onboarding.proof.stage.done",
	current: "onboarding.proof.stage.current",
	stalled: "onboarding.proof.stage.stalled",
	pending: "onboarding.proof.stage.pending",
};

function stageLabel(stage: Exclude<TestStage, "not_started">, test: TestProof): string {
	switch (stage) {
		case "waiting_for_machine":
			return translate("onboarding.proof.stage.waiting");
		case "picked_up":
			return test.runner
				? translate("onboarding.proof.stage.pickedUpBy", { runner: test.runner.name })
				: translate("onboarding.proof.stage.pickedUp");
		case "working":
			return translate("onboarding.proof.stage.working");
		case "answered":
			return test.answeredInSeconds === null
				? translate("onboarding.proof.stage.answered")
				: translate("onboarding.proof.stage.answeredIn", { n: test.answeredInSeconds });
	}
}

function stagesOf(test: TestProof): readonly TestStageViewModel[] {
	if (test.stage === "not_started") {
		return [];
	}
	const reached = stageOrder.indexOf(test.stage);
	return stageOrder.map((stage, index): TestStageViewModel => {
		const state: TestStageState =
			test.stage === "answered" || index < reached
				? "done"
				: index > reached
					? "pending"
					: test.stall
						? "stalled"
						: "current";
		const label = stageLabel(stage, test);
		return {
			key: stage,
			label,
			state,
			srLabel: translate("onboarding.proof.sr", { label, status: translate(stageStatus[state]) }),
		};
	});
}

const stallTitles: Readonly<Record<StallReason, TranslationKey>> = {
	machine_offline: "onboarding.proof.stall.offline.title",
	session_failed: "onboarding.proof.stall.failed.title",
	usage_limit: "onboarding.proof.stall.limit.title",
};

/** Why a stage stalls, and what to do: the machine offline → `hub daemon status`; a failed session → its error; a usage limit → the wake ask. */
function stallOf(test: TestProof): TestStallViewModel | null {
	if (!test.stall) {
		return null;
	}
	const { reason, error } = test.stall;
	const title = translate(stallTitles[reason]);
	switch (reason) {
		case "machine_offline":
			return {
				reason,
				title,
				body: translate("onboarding.proof.stall.offline.body"),
				command: "hub daemon status",
				link: null,
			};
		case "session_failed":
			return {
				reason,
				title,
				body: error ?? translate("onboarding.proof.stall.failed.unknown"),
				command: "hub doctor",
				link: null,
			};
		case "usage_limit":
			return {
				reason,
				title,
				body: translate("onboarding.proof.stall.limit.body"),
				command: null,
				// The ask (`test.stall.askId`) is in the inbox; the inbox has no link to one ask yet.
				link: { href: paths.inbox, label: translate("onboarding.proof.stall.limit.link") },
			};
	}
}

function testStep(test: TestProof, context: ProofContext): TestStepViewModel {
	const phase = test.stage === "not_started" ? "compose" : test.done ? "answered" : "running";
	const draft = context.draft ?? test.suggestedBody;
	const stalled = test.stall !== null;
	return {
		...frame(
			"test",
			"onboarding.proof.test.label",
			"onboarding.proof.test.hint",
			test.done ? "done" : stalled ? "problem" : "todo",
		),
		phase,
		draft,
		canSend: phase === "compose" && draft.trim() !== "" && context.send !== "pending",
		sending: context.send === "pending",
		sendFailed: context.send === "failed",
		stages: stagesOf(test),
		stall: stallOf(test),
	};
}

export function allSetOf(proof: OnboardingProof): AllSetViewModel | null {
	if (!proof.allSet) {
		return null;
	}
	return {
		title: translate("onboarding.proof.allSet.title"),
		summary: translate("onboarding.proof.allSet.summary"),
		facts: [
			{
				key: "hub",
				label: translate("onboarding.proof.allSet.hub"),
				value: proof.allSet.hubVersion,
			},
			{
				key: "runner",
				label: translate("onboarding.proof.allSet.runner"),
				value: proof.allSet.runnerName,
			},
			...(proof.allSet.harness === null
				? []
				: [
						{
							key: "harness",
							label: translate("onboarding.proof.allSet.harness"),
							value: proof.allSet.harness,
						},
					]),
		],
	};
}

/** The three proof steps and All set, from what the hub says. The hub decides what is done; this only words it. */
export function proofViewModel(proof: OnboardingProof, context: ProofContext): ProofViewModel {
	return {
		machine: machineStep(proof.machine),
		agent: agentStep(proof.agent, context.now),
		test: testStep(proof.test, context),
		allSet: allSetOf(proof),
		done: [proof.machine.done, proof.agent.done, proof.test.done].filter(Boolean).length,
	};
}

/** How sending the test message stands (a request's status, or null before it started). */
export function sendStateOf(status: "pending" | "done" | "failed" | null): ProofContext["send"] {
	return status === "pending" ? "pending" : status === "failed" ? "failed" : "idle";
}

/** The page isn't ready: failed once any of its reads failed, otherwise still loading. */
export function unreadyOf(
	...loads: readonly ("loading" | "ready" | "failed")[]
): "loading" | "failed" {
	return loads.includes("failed") ? "failed" : "loading";
}
