import { type ChangeEvent, type FormEvent, useEffect, useId } from "react";
import { contextOf } from "@/core/actions/action";
import { useInjected } from "@/core/di/use-injected";
import {
	useLoadStatusRepository,
	useRequestStatusRepository,
} from "@/core/repositories/use-request-status.repository";
import { ActionServiceToken } from "@/core/services/action.service";
import { ViewScopeServiceToken } from "@/core/services/view-scope.service";
import { paths } from "@/shared/lib/paths";
import {
	useAgentProfileRepository,
	useMyAgentIdRepository,
	useProfileDraftRepository,
} from "../repositories/use-profiles.repository";
import {
	mentionLine,
	nameProblem,
	profileChange,
	profileForm,
	toProfileSaveContext,
} from "../services/profiles.mapper";
import { ProfilesServiceToken } from "../services/profiles.service";

/**
 * Settings → My agent: the owner's form for their agent's name and profile (#402; there is one place to edit). The hub
 * decides who may (`set_agent_profile` is owner-only) and whether a name is free: `name_taken` shows its hint at the
 * field. The written part follows `agent.profile_updated`; the form keeps what was typed until it matches the profile again.
 */
export function useAgentProfileEditor() {
	const service = useInjected(ProfilesServiceToken);
	const actions = useInjected(ActionServiceToken);
	const scopes = useInjected(ViewScopeServiceToken);
	const scope = useId();
	const agentId = useMyAgentIdRepository();
	const profile = useAgentProfileRepository(agentId ?? "");
	const draft = useProfileDraftRepository(scope);
	const load = useLoadStatusRepository(scope, "profile");
	const save = useRequestStatusRepository(scope, "save");

	useEffect(() => {
		if (agentId) {
			void scopes.track(scope, "profile", () => service.loadProfile(agentId));
		}
		return () => void scopes.end(scope);
	}, [scopes, scope, service, agentId]);

	const change = profile ? profileChange(profile, draft) : {};
	const dirty = Object.keys(change).length > 0;
	return {
		viewModel: {
			status: profile ? ("ready" as const) : load,
			form: profile ? profileForm(profile, draft) : null,
			derivedName: profile?.customName ? "" : (profile?.name ?? ""),
			mentionLine: profile ? mentionLine(profile) : null,
			nameProblem: nameProblem(draft),
			publicHref: agentId ? paths.agentProfile(agentId) : paths.agents,
			saving: save === "pending",
			saveFailed: save === "failed" && nameProblem(draft) === null,
			canSave: dirty && save !== "pending",
		},
		handlers: {
			onRetry: () => {
				if (agentId) {
					void scopes.track(scope, "profile", () => service.loadProfile(agentId));
				}
			},
			onNameChange: (event: ChangeEvent<HTMLInputElement>) =>
				void service.changeDraft(scope, { name: event.target.value, problem: null }),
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
					void scopes.track(scope, "save", async () => {
						const result = await actions.request(
							"profile.save",
							contextOf(toProfileSaveContext(change)),
						);
						void service.changeDraft(scope, {
							problem: result.ok
								? null
								: {
										code: result.failure.code,
										hint: result.failure.hint ?? result.failure.title,
									},
						});
						return result;
					});
				}
			},
		},
	};
}
