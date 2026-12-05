import { contextOf } from "@/core/actions/action";
import { useInjected } from "@/core/di/use-injected";
import { translate } from "@/core/i18n/translate";
import { ActionServiceToken } from "@/core/services/action.service";
import { formatBinding } from "@/shared/lib/chord";
import { isMacPlatform } from "@/shared/lib/platform";
import { useSessionRepository } from "../repositories/use-session.repository";

/** Who is signed in, and the profile menu's entries: Settings and signing out (#283). */
export function useAccount() {
	const actions = useInjected(ActionServiceToken);
	const { me } = useSessionRepository();
	return {
		viewModel: me
			? {
					signedIn: true as const,
					name: me.user.display_name,
					handle: translate("actor.handle", { handle: me.user.handle }),
					settingsKeys: formatBinding("mod+,", isMacPlatform()),
				}
			: { signedIn: false as const },
		handlers: {
			onOpenSettings: () => void actions.runById("settings.open", contextOf({})),
			onSignOut: () => void actions.runById("session.signOut", contextOf({})),
		},
	};
}
