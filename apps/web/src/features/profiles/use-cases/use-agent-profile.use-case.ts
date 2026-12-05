import { type ChangeEvent, type FormEvent, useEffect, useId } from "react";
import { contextOf } from "@/core/actions/action";
import { useInjected } from "@/core/di/use-injected";
import { translate } from "@/core/i18n/translate";
import {
	useLoadStatusRepository,
	useRequestStatusRepository,
} from "@/core/repositories/use-request-status.repository";
import { ActionServiceToken } from "@/core/services/action.service";
import { ViewScopeServiceToken } from "@/core/services/view-scope.service";
import {
	useAgentProfileRepository,
	useMyAgentIdRepository,
	useProfileDraftRepository,
} from "../repositories/use-profiles.repository";
import { profileChange, profileForm, toProfileSaveContext } from "../services/profiles.mapper";
import { ProfilesServiceToken } from "../services/profiles.service";

/**
 * An agent's profile page: everyone reads it; its owner also gets the form to change it (the hub decides who may:
 * `set_agent_profile` is owner-only). The written part follows `agent.profile_updated`; the form keeps what was typed
 * until it matches the profile again.
 */
export function useAgentProfile(agentId: string) {
	const service = useInjected(ProfilesServiceToken);
	const actions = useInjected(ActionServiceToken);
	const scopes = useInjected(ViewScopeServiceToken);
	const scope = useId();
	const profile = useAgentProfileRepository(agentId);
	const draft = useProfileDraftRepository(scope);
	const myAgentId = useMyAgentIdRepository();
	const load = useLoadStatusRepository(scope, "profile");
	const save = useRequestStatusRepository(scope, "save");

	useEffect(() => {
		void scopes.track(scope, "profile", () => service.loadProfile(agentId));
		return () => void scopes.end(scope);
	}, [scopes, scope, service, agentId]);

	const change = profile ? profileChange(profile, draft) : {};
	const dirty = Object.keys(change).length > 0;
	return {
		viewModel: {
			status: profile ? ("ready" as const) : load,
			profile,
			handle: profile ? translate("profiles.handle", { handle: profile.handle }) : "",
			onBehalfOf: profile?.onBehalfOf ? translate("profiles.onBehalfOf", profile.onBehalfOf) : null,
			canEdit: profile !== null && profile.agentId === myAgentId,
			form: profile ? profileForm(profile, draft) : null,
			saving: save === "pending",
			saveFailed: save === "failed",
			canSave: dirty && save !== "pending",
		},
		handlers: {
			onRetry: () => void scopes.track(scope, "profile", () => service.loadProfile(agentId)),
			onDescriptionChange: (event: ChangeEvent<HTMLInputElement>) =>
				void service.changeDraft(scope, { description: event.target.value }),
			onExpertiseChange: (event: ChangeEvent<HTMLTextAreaElement>) =>
				void service.changeDraft(scope, { expertise: event.target.value }),
			onTagsChange: (event: ChangeEvent<HTMLInputElement>) =>
				void service.changeDraft(scope, { tags: event.target.value }),
			onPreferredRepoChange: (event: ChangeEvent<HTMLInputElement>) =>
				void service.changeDraft(scope, { preferredRepo: event.target.value }),
			onSubmit: (event: FormEvent<HTMLFormElement>) => {
				event.preventDefault();
				if (dirty && save !== "pending") {
					void scopes.track(scope, "save", () =>
						actions.request("profile.save", contextOf(toProfileSaveContext(change))),
					);
				}
			},
		},
	};
}
