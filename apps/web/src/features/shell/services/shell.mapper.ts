import { type TranslationKey, translate } from "@/core/i18n/translate";
import type { ConnectionStatus } from "@/core/repositories/use-connection-status.repository";
import type { BadgeTone } from "@/shared/ui/badge";
import type { IconName } from "@/shared/ui/icon";
import type { NavPlaceViewModel } from "../types/shell.types";

/**
 * The places the sidebar links to besides the conversations (docs/design/05, section 2): work in progress (the home),
 * your agent's cockpit and the agents directory. Teams and Overview have no sidebar entry until they have a feature;
 * their routes stay.
 */
const places = {
	work: { to: "/", label: "nav.work", icon: "work" },
	sessions: { to: "/sessions", label: "nav.sessions", icon: "agent" },
	agents: { to: "/agents", label: "nav.agents", icon: "teams" },
} as const satisfies Record<string, { to: string; label: TranslationKey; icon: IconName }>;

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

/** The sidebar's places. */
export function toNavPlaceViewModels(): Record<keyof typeof places, NavPlaceViewModel> {
	const view = (place: (typeof places)[keyof typeof places]): NavPlaceViewModel => ({
		to: place.to,
		label: translate(place.label),
		icon: place.icon,
	});
	return { work: view(places.work), sessions: view(places.sessions), agents: view(places.agents) };
}

/** The event stream's status as the shell's badge shows it. */
export function toConnectionViewModel(status: ConnectionStatus): ConnectionViewModel {
	return { label: translate(connection[status].label), tone: connection[status].tone };
}
