// The proof half of the "Get started" checklist (#800): the three steps after Sign in, each ticked by what the hub
// knows is true (the CLI signed in, the runner online and healthy, an answer that came), not by what was registered.
//
// `OnboardingProof` is the read model of `get_onboarding_proof` (`adapters/proof.adapter.ts` maps it). The server decides
// every `done`: the web only shows it.

import type { Actor } from "@/features/channels";

/** You and your agent: who the test message is from, and the handle of who it goes to. */
export interface ProofMe {
	readonly actor: Actor;
	readonly agentHandle: string;
}

/** The runner's presence on the hub. */
type ProofPresence = "online" | "offline" | "never_seen";

export interface ProofRunner {
	readonly id: string;
	/** What the person called the machine. */
	readonly name: string;
}

/** One of the `setup` checks the daemon reports (#798): ✓ or ✗, and the command that fixes a ✗. */
export interface ProofCheck {
	/** `versions`, `harness`, `skill`, `daemon`; an open set, a newer daemon may report checks this app doesn't know. */
	readonly key: string;
	readonly ok: boolean;
	/** What was found, in the daemon's words ("pi 0.9.1 found", "the skill is older than this hub"). */
	readonly detail: string | null;
	/** The command that fixes a failing check, copyable. */
	readonly fix: string | null;
}

/** Set up your machine: the one command, ticked when this person's CLI has signed in and a runner is registered. */
export interface MachineProof {
	readonly done: boolean;
	/** `curl -fsSL <hub>/install | sh`, from the hub; null when the hub isn't a release build and has nothing to install. */
	readonly installCommand: string | null;
	readonly cliSignedIn: boolean;
	readonly runnerRegistered: boolean;
}

/** Your agent is running: live from the runner's presence and its checks; it un-ticks when that breaks. */
export interface AgentProof {
	/** The runner is online and every check passes. */
	readonly done: boolean;
	readonly runner: ProofRunner | null;
	readonly presence: ProofPresence;
	/** RFC 3339; null when the runner never reported. */
	readonly lastSeenAt: string | null;
	/** The harness the daemon uses (`pi`, `claude`), when known. */
	readonly harness: string | null;
	readonly checks: ProofCheck[];
}

/** How far the test message got; each stage is a fact the hub already has from its events. */
export type TestStage =
	| "not_started"
	| "waiting_for_machine"
	| "picked_up"
	| "working"
	| "answered";

/** Why a stage stalled. */
export type StallReason = "machine_offline" | "session_failed" | "usage_limit";

interface TestStall {
	readonly reason: StallReason;
	/** The stage it is stuck in. */
	readonly stage: Exclude<TestStage, "not_started" | "answered">;
	/** The failed session's error, in its own words (`session_failed`). */
	readonly error: string | null;
	/** The ask the owner was given (`usage_limit`). */
	readonly askId: string | null;
}

/** Test it: a normal first message from the person in My agent, and its stages. */
export interface TestProof {
	/** The agent answered. */
	readonly done: boolean;
	readonly stage: TestStage;
	readonly stall: TestStall | null;
	/** The text the button sends unless the person edits it. */
	readonly suggestedBody: string;
	/** The runner that picked it up, from `picked_up` on. */
	readonly runner: ProofRunner | null;
	/** From the message to the answer; set when `stage` is `answered`. */
	readonly answeredInSeconds: number | null;
}

/** All set: what is running, shown once every step is done. */
interface AllSetProof {
	readonly hubVersion: string;
	readonly runnerName: string;
	readonly harness: string | null;
}

/** What the hub says about the three proof steps. */
export interface OnboardingProof {
	readonly machine: MachineProof;
	readonly agent: AgentProof;
	readonly test: TestProof;
	/** Present when the three steps are done. */
	readonly allSet: AllSetProof | null;
}

// --- View models ---------------------------------------------------------------------------------------------------

/** `problem` is a ✗ on a step that was set up: something that worked stopped, or was never right. */
export type ProofStepState = "done" | "todo" | "problem";

/** What every proof step shows: its name, whether it is ticked and why not. */
export interface ProofStepFrameViewModel {
	readonly key: string;
	readonly label: string;
	readonly hint: string;
	readonly state: ProofStepState;
	/** "Done" / "To do" / "Needs attention", for screen readers and the badge. */
	readonly status: string;
}

export interface ProofFactViewModel {
	readonly key: string;
	readonly label: string;
	readonly ok: boolean;
	/** "Daemon is running: passing", for screen readers (the ✓ or ✗ is only a picture). */
	readonly srLabel: string;
}

export interface MachineStepViewModel extends ProofStepFrameViewModel {
	/** Shown until the step is done; null when the hub has nothing to install (`fromSource` says what to do then). */
	readonly command: string | null;
	/** The hub isn't a release build: hub is built from a checkout, and this says so. */
	readonly fromSource: boolean;
	readonly facts: readonly ProofFactViewModel[];
}

export interface ProofCheckViewModel extends ProofFactViewModel {
	readonly detail: string | null;
	readonly fix: string | null;
}

export interface AgentStepViewModel extends ProofStepFrameViewModel {
	/** "Online" / "Offline" / "Not seen yet". */
	readonly presence: string;
	readonly presenceTone: "success" | "danger" | "neutral";
	/** "Last seen 2 min ago", or null. */
	readonly lastSeen: string | null;
	/** "adam-laptop · pi": which runner and harness this is, or null before a runner registered. */
	readonly where: string | null;
	readonly checks: readonly ProofCheckViewModel[];
}

export type TestStageState = "done" | "current" | "stalled" | "pending";

export interface TestStageViewModel {
	readonly key: string;
	readonly label: string;
	readonly state: TestStageState;
	/** "Your agent is working: in progress", for screen readers. */
	readonly srLabel: string;
}

/** A stage that stalls says why and what to do. */
export interface TestStallViewModel {
	readonly reason: StallReason;
	readonly title: string;
	readonly body: string;
	/** What to run, copyable. */
	readonly command: string | null;
	readonly link: { readonly href: string; readonly label: string } | null;
}

export interface TestStepViewModel extends ProofStepFrameViewModel {
	/** `compose`: nothing sent yet; `running`: its stages; `answered`: all done. */
	readonly phase: "compose" | "running" | "answered";
	readonly draft: string;
	readonly canSend: boolean;
	readonly sending: boolean;
	readonly sendFailed: boolean;
	readonly stages: readonly TestStageViewModel[];
	readonly stall: TestStallViewModel | null;
}

export interface AllSetViewModel {
	readonly title: string;
	readonly summary: string;
	readonly facts: readonly {
		readonly key: string;
		readonly label: string;
		readonly value: string;
	}[];
}

/** The proof half of the page. */
export interface ProofViewModel {
	readonly machine: MachineStepViewModel;
	readonly agent: AgentStepViewModel;
	readonly test: TestStepViewModel;
	readonly allSet: AllSetViewModel | null;
	/** Steps done of the three. */
	readonly done: number;
}
