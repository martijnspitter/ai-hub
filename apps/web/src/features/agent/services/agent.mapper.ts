import type { CommandViewData, CommandViewItem } from "@/core/actions/command-view";
import type { ListRow } from "@/core/actions/use-list-selection";
import { formatDateTime } from "@/core/i18n/format";
import { translate } from "@/core/i18n/translate";
import { paths } from "@/shared/lib/paths";
import { shortRepo } from "@/shared/lib/repos";
import { compareTimestamps } from "@/shared/lib/timestamps";
import type { BadgeTone } from "@/shared/ui/badge";
import type { AgentSession, Presence, Runner, SessionState, WakeGrant } from "../types/agent.types";
import { type SessionTail, type SessionTailLookup, sessionTailRun } from "./session-tail.mapper";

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
	/** The owner's keep-awake setting, as the switch shows it. */
	readonly keepAwake: boolean;
	/** The daemon is keeping the computer awake now. */
	readonly keepingAwake: boolean;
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
			keepAwake: r.keepAwake,
			keepingAwake: r.keepingAwake,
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

/** What the cockpit says of your agent's open sessions that acted before saying what they would do (#608). */
export interface ActedSummaryViewModel {
	readonly text: string;
	/** Some session has the note: the line is drawn as a note, else it is quiet text. */
	readonly any: boolean;
}

/** Counts the open sessions with the note; an ended session no longer counts (the copy says so). */
export function actedSummaryViewModel(sessions: readonly AgentSession[]): ActedSummaryViewModel {
	const open = sessions.filter((s) => s.state !== "ended");
	const acted = open.filter((s) => s.actedBeforeSaying);
	const turns = acted.reduce((sum, s) => sum + (s.actedBeforeSaying?.turns ?? 0), 0);
	return {
		any: acted.length > 0,
		text:
			acted.length === 0
				? translate("agent.acted.none")
				: translate("agent.acted.count", { sessions: acted.length, total: open.length, turns }),
	};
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
				? sessionTailRun(
						session.copyTail.sessionId,
						session.copyTail.runnerName ?? "",
						session.copyTail.viewers,
					).data
				: {},
		})),
		...grants.map((grant) => ({
			id: grant.id,
			itemContexts: ["grant"],
			itemData: { grantId: grant.id },
		})),
	];
}

/**
 * The items of the `agent.grants` view (#450): your active thread grants, soonest to expire first, label = the thread's
 * title (its id while the thread isn't loaded), hint = who may wake your agent and since when. `↵` revokes at once (a
 * grant can be made again), `⌘K` opens the thread.
 */
export function toGrantsViewData(input: {
	readonly grants: readonly WakeGrant[] | null;
	readonly titles: Readonly<Record<string, string>>;
	/** Where a thread opens, for those the app already knows in a channel; the others open through `/threads/<id>`. */
	readonly threadPaths?: Readonly<Record<string, string>>;
	readonly now: number;
	readonly state: "loading" | "ready" | "failed";
}): CommandViewData {
	const { grants, titles, threadPaths = {}, now, state } = input;
	if (!grants) {
		return { state: state === "ready" ? "loading" : state, items: [] };
	}
	const items = grants
		.filter((g) => Date.parse(g.expiresAt) > now)
		.sort((a, b) => compareTimestamps(a.expiresAt, b.expiresAt))
		.map((g): CommandViewItem => {
			const sender = translate("agent.grant.sender", {
				name: g.sender.displayName,
				handle: g.sender.handle,
			});
			const granted = translate("agent.grant.granted", { time: formatDateTime(g.createdAt) });
			return {
				id: g.id,
				label: titles[g.threadId] || translate("agent.session.thread", { thread: g.threadId }),
				hint: `${sender} · ${granted}`,
				actions: {
					primary: {
						actionId: "grant.revoke",
						data: { grantId: g.id },
						label: "actions.grant.revoke",
					},
					more: [
						{
							actionId: "nav.open",
							data: { path: threadPaths[g.threadId] ?? paths.thread(g.threadId) },
							label: "actions.stop.openThread",
						},
					],
				},
				detail: {
					sender,
					granted,
					expires: translate("agent.grant.expires", { time: formatDateTime(g.expiresAt) }),
				},
			};
		});
	return { state: "ready", items };
}
