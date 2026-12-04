import { contextOf } from "@/core/actions/action";
import { useInjected } from "@/core/di/use-injected";
import { translate } from "@/core/i18n/translate";
import { ActionServiceToken } from "@/core/services/action.service";
import { useSessionRepository } from "../repositories/use-session.repository";

/** Who is signed in, and signing out. */
export function useAccount() {
	const actions = useInjected(ActionServiceToken);
	const { me } = useSessionRepository();
	return {
		viewModel: me
			? {
					signedIn: true as const,
					name: me.user.display_name,
					handle: translate("actor.handle", { handle: me.user.handle }),
				}
			: { signedIn: false as const },
		handlers: { onSignOut: () => void actions.runById("session.signOut", contextOf({})) },
	};
}
