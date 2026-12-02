import { type TranslationKey, translate } from "@/core/i18n/translate";
import {
	type ConnectionStatus,
	useConnectionStatusRepository,
} from "@/core/repositories/use-connection-status.repository";
import type { BadgeTone } from "@/shared/ui/badge";

/**
 * The interaction levels from docs/design/00-exploration.md §4 that have no chat yet, and your agent's cockpit. Me,
 * direct and channels are the conversation list (the chat feature), the inbox has its own entry.
 */
const levels = [
	{ to: "/agent", label: "nav.agent", later: false },
	{ to: "/teams", label: "nav.teams", later: true },
	{ to: "/overview", label: "nav.overview", later: true },
] as const satisfies ReadonlyArray<{ to: string; label: TranslationKey; later: boolean }>;

export type LevelPath = (typeof levels)[number]["to"];

const connection: Record<ConnectionStatus, { label: TranslationKey; tone: BadgeTone }> = {
	idle: { label: "connection.idle", tone: "neutral" },
	connecting: { label: "connection.connecting", tone: "warning" },
	open: { label: "connection.open", tone: "success" },
	reconnecting: { label: "connection.reconnecting", tone: "warning" },
	closed: { label: "connection.closed", tone: "neutral" },
};

export function useAppShell() {
	const status = useConnectionStatusRepository();
	return {
		viewModel: {
			levels: levels.map((level) => ({
				to: level.to,
				label: translate(level.label),
				later: level.later,
			})),
			connection: { label: translate(connection[status].label), tone: connection[status].tone },
		},
		handlers: {},
	};
}
