import { translate } from "@/core/i18n/translate";
import { useSessionRepository } from "../repositories/use-session.repository";
import { initialsOf } from "../services/account.mapper";

/** Settings → Profile: who you are on this hub, as the hub knows you (read-only until the hub has a command to change it). */
export function useProfileSettings() {
	const { me } = useSessionRepository();
	return {
		viewModel: me
			? {
					signedIn: true as const,
					name: me.user.display_name,
					handle: translate("actor.handle", { handle: me.user.handle }),
					email: me.user.email,
					initials: initialsOf(me.user.display_name),
				}
			: { signedIn: false as const },
	};
}
