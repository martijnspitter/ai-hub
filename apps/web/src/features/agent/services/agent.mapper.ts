import type { ListRow } from "@/core/actions/use-list-selection";
import { formatDateTime } from "@/core/i18n/format";
import { translate } from "@/core/i18n/translate";
import { shortRepo } from "@/shared/lib/repos";
import { compareTimestamps } from "@/shared/lib/timestamps";
import type { BadgeTone } from "@/shared/ui/badge";
import type { AgentSession, Presence, Runner, SessionState, WakeGrant } from "../types/agent.types";
import type { SessionTail, SessionTailLookup } from "./session-tail.mapper";

export interface PresenceViewModel {
	readonly label: string;
	readonly tone: BadgeTone;
	/** What it means for a message you send now. */
	readonly hint: string;
}

const presenceTones: Record<Presence, BadgeTone> = {
	working: "accent",
	idle: "success",
	offline: "neutral",
};

/**
 * How an agent's presence reads: offline means messages are queued until one of its runners connects. An offline agent
 * that never had a runner that isn't revoked (`since` is null) can't wake at all: "offline · no runner" (#167).
 */
export function presenceViewModel(presence: Presence, since: string | null): PresenceViewModel {
	switch (presence) {
		case "working":
			return {
				label: translate("agent.presence.working"),
				tone: presenceTones.working,
				hint: translate("agent.presence.workingHint"),
			};
		case "idle":
			return {
				label: translate("agent.presence.idle"),
				tone: presenceTones.idle,
				hint: translate("agent.presence.idleHint"),
			};
		default:
			if (since === null) {
				return {
					label: translate("agent.presence.offlineNoRunner"),
					tone: presenceTones.offline,
					hint: translate("agent.presence.offlineNoRunnerHint"),
				};
			}
			return {
				label: translate("agent.presence.offlineQueued"),
				tone: presenceTones.offline,
				hint: translate("agent.presence.offlineHint"),
			};
	}
}

export interface RunnerViewModel {
	readonly id: string;
	readonly name: string;
	readonly presence: string;
	readonly tone: BadgeTone;
	readonly since: string;
	readonly harnesses: string;
	/** "nono 0.83.0", or "no isolation". */
	readonly isolation: string;
	readonly repos: readonly string[];
}

/** Your agent's runners, working ones first, then idle, then offline; by name within each. */
export function runnersViewModel(runners: readonly Runner[]): RunnerViewModel[] {
	const rank: Record<Presence, number> = { working: 0, idle: 1, offline: 2 };
	return [...runners]
		.sort((a, b) => rank[a.presence] - rank[b.presence] || a.name.localeCompare(b.name))
		.map((r) => ({
			id: r.id,
			name: r.name,
			presence: translate(`agent.presence.${r.presence}`),
			tone: presenceTones[r.presence],
			since: translate("agent.runner.since", { time: formatDateTime(r.presenceChangedAt) }),
			harnesses:
				r.harnesses.length > 0
					? r.harnesses.join(translate("chat.separator"))
					: translate("agent.none"),
			isolation:
				r.isolation.name === "none"
					? translate("agent.runner.isolation.none")
					: translate("agent.runner.isolation", {
							name: r.isolation.name,
							version: r.isolation.version,
						}).trim(),
			repos: r.repos,
		}));
}

const stateTones: Record<SessionState, BadgeTone> = {
	starting: "accent",
	working: "accent",
	waiting: "warning",
	idle: "neutral",
	ended: "neutral",
};

export interface SessionViewModel {
	readonly id: string;
	readonly thread: string;
	readonly harness: string;
	readonly state: string;
	readonly tone: BadgeTone;
	/** Who runs it now, or null when nobody holds it (or the hold expired by `now`). */
	readonly heldBy: string | null;
	/** The repo it works in without its host (`acme/web-app`), or null. */
	readonly repo: string | null;
	/** Why it waits (the commands a work turn was denied), or null. */
	readonly note: string | null;
	readonly updated: string;
	/** "Copy terminal command" (#413): only on a session of your own agent. */
	readonly copyTail: SessionTail | null;
}

/** Your agent's thread sessions, newest activity first; ended ones last. */
export function sessionsViewModel(
	sessions: readonly AgentSession[],
	now: number,
	tails?: SessionTailLookup,
): SessionViewModel[] {
	return [...sessions]
		.sort(
			(a, b) =>
				Number(a.state === "ended") - Number(b.state === "ended") ||
				compareTimestamps(b.updatedAt, a.updatedAt),
		)
		.map((s) => ({
			id: s.id,
			thread: translate("agent.session.thread", { thread: s.threadId }),
			harness: translate("agent.session.harness", {
				harness: s.harness,
				mode: translate(`agent.mode.${s.mode}`),
			}),
			state: translate(`agent.state.${s.state}`),
			tone: stateTones[s.state],
			heldBy:
				s.holder && s.heldUntil && Date.parse(s.heldUntil) > now
					? translate("agent.session.heldBy", { holder: s.holder })
					: null,
			repo: s.repo ? shortRepo(s.repo) : null,
			note: s.note,
			updated: formatDateTime(s.updatedAt),
			copyTail: tails?.ofSession(s.id, s.agentId) ?? null,
		}));
}

export interface WakeGrantViewModel {
	readonly id: string;
	/** Who may wake your agent: "Bob (@bob)". */
	readonly sender: string;
	readonly thread: string;
	readonly expires: string;
}

/** Your thread grants that still count at `now`, the soonest to expire first. */
export function wakeGrantsViewModel(
	grants: readonly WakeGrant[],
	now: number,
): WakeGrantViewModel[] {
	return grants
		.filter((g) => Date.parse(g.expiresAt) > now)
		.sort((a, b) => compareTimestamps(a.expiresAt, b.expiresAt))
		.map((g) => ({
			id: g.id,
			sender: translate("agent.grant.sender", {
				name: g.sender.displayName,
				handle: g.sender.handle,
			}),
			thread: translate("agent.session.thread", { thread: g.threadId }),
			expires: translate("agent.grant.expires", { time: formatDateTime(g.expiresAt) }),
		}));
}

/** The cockpit's sessions, then its grants, as one selectable list; a grant's own action is revoking it. */
export function toCockpitRows(
	sessions: readonly SessionViewModel[],
	grants: readonly WakeGrantViewModel[],
): ListRow[] {
	return [
		...sessions.map((session) => ({
			id: session.id,
			itemContexts: session.copyTail ? ["own-session"] : [],
			itemData: session.copyTail
				? { sessionId: session.copyTail.sessionId, runnerName: session.copyTail.runnerName ?? "" }
				: {},
		})),
		...grants.map((grant) => ({
			id: grant.id,
			itemContexts: ["grant"],
			itemData: { grantId: grant.id },
		})),
	];
}
