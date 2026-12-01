import { type TranslationKey, translate } from "@/core/i18n/translate";
import {
	type ConnectionStatus,
	useConnectionStatusRepository,
} from "@/core/repositories/use-connection-status.repository";
import type { BadgeTone } from "@/shared/ui/badge";

/** The interaction levels from docs/design/00-exploration.md §4, in navigation order. */
const levels = [
	{ to: "/me", label: "nav.me", later: false },
	{ to: "/direct", label: "nav.direct", later: false },
	{ to: "/teams", label: "nav.teams", later: true },
	{ to: "/channels", label: "nav.channels", later: false },
	{ to: "/overview", label: "nav.overview", later: true },
	{ to: "/inbox", label: "nav.inbox", later: true },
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
