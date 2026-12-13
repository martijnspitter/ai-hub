import { translate } from "@/core/i18n/translate";
import type { ActedNote, AgentSession, Runner } from "../types/agent.types";

/** What the "Copy terminal command" action needs of a session: its id and the name of the runner it runs on, if known. */
export interface SessionTail {
	readonly sessionId: string;
	readonly runnerName: string | null;
	/** The viewers its runner can open a live view in (#706); empty when none: then only "Copy terminal command". */
	readonly viewers: readonly string[];
	/** The button's label: "Watch live" with a viewer, "Copy terminal command" without (it replaces the copy). */
	readonly label: string;
	/** The quiet note of #608, when the session acted before saying what it would do; null otherwise. */
	readonly actedNote: ActedNote | null;
}

/** The note a session carries, or null when no turn of it acted first. */
export function actedNoteOf(session: AgentSession | undefined): ActedNote | null {
	const acted = session?.actedBeforeSaying;
	if (!acted) {
		return null;
	}
	return {
		text: translate("session.acted.note"),
		title: acted.tool ? translate("session.acted.tool", { tool: acted.tool }) : null,
	};
}

/**
 * What a view asks to decide whether a session line gets "Copy terminal command" (#413). Only sessions of your own
 * agent give one: the transcript is on your runner's machine, and nobody else can read it there. The hub stays the
 * authority; this only keeps the action off lines it could never work for.
 */
export interface SessionTailLookup {
	/** A session by id, owned by `agentId`. */
	ofSession(sessionId: string, agentId: string): SessionTail | null;
	/** The newest open session of `agentId` in a thread, if the cockpit's sessions know one. */
	ofThread(threadId: string, agentId: string): SessionTail | null;
}

/** What the session-line button runs: "Watch live" when a viewer is there, else "Copy terminal command" (#706). */
export function sessionTailRun(
	sessionId: string,
	runnerName: string,
	viewers: readonly string[],
): { readonly actionId: string; readonly data: Readonly<Record<string, string>> } {
	return {
		actionId: viewers.length > 0 ? "session.watch" : "session.copyTailCommand",
		data: { sessionId, runnerName, viewers: viewers.join(",") },
	};
}

function tailLabel(viewers: readonly string[]): string {
	return translate(viewers.length > 0 ? "session.watch.label" : "session.tail.copy");
}

/** The command that follows a session's transcript on the machine that runs it (`hub session tail`, #400). */
export function sessionTailCommand(sessionId: string): string {
	return `hub session tail ${sessionId} --follow`;
}

function tailOf(
	session: AgentSession,
	runners: Readonly<Record<string, Runner>> | null,
): SessionTail {
	const runner = session.runnerId ? runners?.[session.runnerId] : undefined;
	const viewers = runner?.canOpenViews ?? [];
	return {
		sessionId: session.id,
		runnerName: runner?.name ?? null,
		viewers,
		label: tailLabel(viewers),
		actedNote: actedNoteOf(session),
	};
}

/** Looks sessions up in what the cockpit has read (none before it has). `myAgentId` is who the web acts for. */
export function createSessionTailLookup(
	myAgentId: string | null,
	sessions: Readonly<Record<string, AgentSession>> | null,
	runners: Readonly<Record<string, Runner>> | null,
): SessionTailLookup {
	const isMine = (agentId: string) => myAgentId !== null && agentId === myAgentId;
	return {
		ofSession(sessionId, agentId) {
			if (!isMine(agentId)) {
				return null;
			}
			const session = sessions?.[sessionId];
			if (session && session.agentId !== agentId) {
				return null;
			}
			return session
				? tailOf(session, runners)
				: { sessionId, runnerName: null, viewers: [], label: tailLabel([]), actedNote: null };
		},
		ofThread(threadId, agentId) {
			if (!isMine(agentId)) {
				return null;
			}
			const open = Object.values(sessions ?? {})
				.filter((s) => s.threadId === threadId && s.agentId === agentId && s.state !== "ended")
				.sort((a, b) => b.updatedAt.localeCompare(a.updatedAt))[0];
			return open ? tailOf(open, runners) : null;
		},
	};
}
