import type { TranslationKey } from "@/core/i18n/translate";
import { translate } from "@/core/i18n/translate";
import type {
	ActivityIndicatorViewModel,
	AgentActivity,
	IndicatorLineViewModel,
} from "../types/activity.types";

/** How many agents get their own line; the rest are counted. */
export const MAX_LINES = 3;

/** Our own list of verbs (ADR-0003), one translation key each: a locale has its own list of the same keys. */
export const VERB_KEYS: readonly TranslationKey[] = [
	"indicator.verbs.thinking",
	"indicator.verbs.pondering",
	"indicator.verbs.mulling",
	"indicator.verbs.reading",
	"indicator.verbs.weighing",
	"indicator.verbs.drafting",
	"indicator.verbs.sketching",
	"indicator.verbs.connecting",
	"indicator.verbs.untangling",
	"indicator.verbs.tinkering",
	"indicator.verbs.figuring",
	"indicator.verbs.brewing",
	"indicator.verbs.considering",
	"indicator.verbs.piecing",
];

/** A small seeded generator (mulberry32), so a turn's order is the same on every render and in every test. */
function generator(seed: string): () => number {
	let h = 1779033703 ^ seed.length;
	for (let i = 0; i < seed.length; i++) {
		h = Math.imul(h ^ seed.charCodeAt(i), 3432918353);
		h = (h << 13) | (h >>> 19);
	}
	let a = h >>> 0;
	return () => {
		a = (a + 0x6d2b79f5) >>> 0;
		let t = a;
		t = Math.imul(t ^ (t >>> 15), t | 1);
		t ^= t + Math.imul(t ^ (t >>> 7), t | 61);
		return ((t ^ (t >>> 14)) >>> 0) / 4294967296;
	};
}

/** The verbs in an order of their own for one turn (the same seed always gives the same order). */
export function shuffledVerbs(seed: string): readonly string[] {
	const random = generator(seed);
	const keys = [...VERB_KEYS];
	for (let i = keys.length - 1; i > 0; i--) {
		const j = Math.floor(random() * (i + 1));
		[keys[i], keys[j]] = [keys[j] as TranslationKey, keys[i] as TranslationKey];
	}
	return keys.map((key) => translate(key));
}

/** "24s", "1m 05s": how long a turn has been going. */
export function formatElapsed(seconds: number): string {
	const whole = Math.max(0, Math.floor(seconds));
	if (whole < 60) {
		return translate("activity.elapsed.seconds", { seconds: whole });
	}
	return translate("activity.elapsed.minutes", {
		minutes: Math.floor(whole / 60),
		seconds: String(whole % 60).padStart(2, "0"),
	});
}

function line(a: AgentActivity): IndicatorLineViewModel {
	const base: IndicatorLineViewModel = {
		id: a.agentId,
		kind: "plain",
		text: "",
		note: null,
		before: "",
		after: "",
		verbs: [],
		since: a.since,
		formatElapsed: (seconds) =>
			translate("activity.elapsed.label", { time: formatElapsed(seconds) }),
		handle: a.handle,
		tryAgainLabel: translate("activity.tryAgain"),
	};
	const name = a.name;
	switch (a.state) {
		case "queued":
			return {
				...base,
				text: translate("activity.queued", { name }),
				note: a.runnerOffline ? translate("activity.queued.offline") : null,
			};
		case "needs_approval":
			return {
				...base,
				text: translate("activity.needsApproval", { owner: a.ownerName ?? name }),
			};
		case "starting":
			return { ...base, text: translate("activity.starting", { name }) };
		case "working":
			return {
				...base,
				kind: "working",
				text: translate("activity.working.reduced", { name }),
				before: translate("activity.working.before", { name }),
				after: translate("activity.working.after"),
				verbs: shuffledVerbs(`${a.agentId}:${a.since}`),
			};
		case "waiting":
			return { ...base, text: translate("activity.waiting", { name }) };
		case "failed":
			return { ...base, kind: "failed", text: translate("activity.failed", { name }) };
	}
}

/**
 * One line per agent that will answer or is answering in the thread, oldest first, at most MAX_LINES and then
 * "+N more". Pure: the rotation of the verb and the running clock are the view's.
 */
export function toActivityIndicator(
	activities: readonly AgentActivity[],
): ActivityIndicatorViewModel {
	const lines = activities.slice(0, MAX_LINES).map(line);
	const rest = activities.length - lines.length;
	return { lines, more: rest > 0 ? translate("activity.more", { count: rest }) : null };
}
