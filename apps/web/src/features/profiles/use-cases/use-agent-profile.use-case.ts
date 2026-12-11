import { useEffect, useId } from "react";
import { usePlace } from "@/core/actions/use-place";
import { useInjected } from "@/core/di/use-injected";
import { translate } from "@/core/i18n/translate";
import { useLoadStatusRepository } from "@/core/repositories/use-request-status.repository";
import { ViewScopeServiceToken } from "@/core/services/view-scope.service";
import { paths } from "@/shared/lib/paths";
import {
	useAgentProfileRepository,
	useMyAgentIdRepository,
} from "../repositories/use-profiles.repository";
import { ProfilesServiceToken } from "../services/profiles.service";

/**
 * An agent's profile page: everyone reads it; its owner gets a link to Settings → My agent, the one place to edit it
 * (#402). The page follows `agent.profile_updated`.
 */
export function useAgentProfile(agentId: string) {
	const service = useInjected(ProfilesServiceToken);
	const scopes = useInjected(ViewScopeServiceToken);
	const scope = useId();
	const profile = useAgentProfileRepository(agentId);
	const myAgentId = useMyAgentIdRepository();
	usePlace("agent", { agentId });
	const load = useLoadStatusRepository(scope, "profile");

	useEffect(() => {
		void scopes.track(scope, "profile", () => service.loadProfile(agentId));
		return () => void scopes.end(scope);
	}, [scopes, scope, service, agentId]);

	return {
		viewModel: {
			status: profile ? ("ready" as const) : load,
			profile,
			handle: profile ? translate("profiles.handle", { handle: profile.handle }) : "",
			onBehalfOf: profile?.onBehalfOf ? translate("profiles.onBehalfOf", profile.onBehalfOf) : null,
			canEdit: profile !== null && profile.agentId === myAgentId,
			editHref: paths.agentSettings,
		},
		handlers: {
			onRetry: () => void scopes.track(scope, "profile", () => service.loadProfile(agentId)),
		},
	};
}
