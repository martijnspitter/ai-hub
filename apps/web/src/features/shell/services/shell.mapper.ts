import { type TranslationKey, translate } from "@/core/i18n/translate";
import type { ConnectionStatus } from "@/core/repositories/use-connection-status.repository";
import type { BadgeTone } from "@/shared/ui/badge";

/**
 * Work in progress (the home page), the interaction levels from docs/design/00-exploration.md §4 that have no chat yet, and your agent's cockpit. Me,
 * direct and channels are the conversation list (the chat feature), the inbox has its own entry.
 */
const levels = [
	{ to: "/", label: "nav.work", later: false },
	{ to: "/agent", label: "nav.agent", later: false },
	{ to: "/teams", label: "nav.teams", later: true },
	{ to: "/overview", label: "nav.overview", later: true },
] as const satisfies ReadonlyArray<{ to: string; label: TranslationKey; later: boolean }>;

export type LevelPath = (typeof levels)[number]["to"];

export interface NavLevelViewModel {
	readonly to: LevelPath;
	readonly label: string;
	/** It has a place in the shell but no feature yet. */
	readonly later: boolean;
}

export interface ConnectionViewModel {
	readonly label: string;
	readonly tone: BadgeTone;
}

const connection: Record<ConnectionStatus, { label: TranslationKey; tone: BadgeTone }> = {
	idle: { label: "connection.idle", tone: "neutral" },
	connecting: { label: "connection.connecting", tone: "warning" },
	open: { label: "connection.open", tone: "success" },
	reconnecting: { label: "connection.reconnecting", tone: "warning" },
	closed: { label: "connection.closed", tone: "neutral" },
};

/** The levels in the sidebar's navigation, in order. */
export function toNavLevelViewModels(): NavLevelViewModel[] {
	return levels.map((level) => ({
		to: level.to,
		label: translate(level.label),
		later: level.later,
	}));
}

/** The event stream's status as the shell's badge shows it. */
export function toConnectionViewModel(status: ConnectionStatus): ConnectionViewModel {
	return { label: translate(connection[status].label), tone: connection[status].tone };
}
