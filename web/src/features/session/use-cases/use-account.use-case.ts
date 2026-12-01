import { useInjected } from "@/core/di/use-injected";
import { translate } from "@/core/i18n/translate";
import { useSessionRepository } from "../repositories/use-session.repository";
import { SessionServiceToken } from "../services/session.service";

/** Who is signed in, and signing out. */
export function useAccount() {
	const service = useInjected(SessionServiceToken);
	const { me } = useSessionRepository();
	return {
		viewModel: me
			? {
					signedIn: true as const,
					name: me.user.display_name,
					handle: translate("actor.handle", { handle: me.user.handle }),
				}
			: { signedIn: false as const },
		handlers: { onSignOut: () => service.signOut() },
	};
}
