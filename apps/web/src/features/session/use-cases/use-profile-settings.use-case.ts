import { type ChangeEvent, type FormEvent, useEffect, useId } from "react";
import { contextOf } from "@/core/actions/action";
import { useInjected } from "@/core/di/use-injected";
import { translate } from "@/core/i18n/translate";
import { useRequestStatusRepository } from "@/core/repositories/use-request-status.repository";
import { ActionServiceToken } from "@/core/services/action.service";
import { ViewScopeServiceToken } from "@/core/services/view-scope.service";
import { useProfileFormRepository } from "../repositories/use-profile-form.repository";
import { useSessionRepository } from "../repositories/use-session.repository";
import { initialsOf } from "../services/account.mapper";
import {
	displayNameOf,
	nameToSave,
	problemOf,
	toSetNameContext,
} from "../services/profile-form.mapper";
import { SessionServiceToken } from "../services/session.service";

/**
 * Settings → Profile: who you are on this hub. You change your display name (`set_me`, with your `version` as the
 * `If-Match`); the handle is fixed. A stale version reads you again and says so. The name follows `user.profile_updated`.
 */
export function useProfileSettings() {
	const { me } = useSessionRepository();
	const service = useInjected(SessionServiceToken);
	const actions = useInjected(ActionServiceToken);
	const scopes = useInjected(ViewScopeServiceToken);
	const scope = useId();
	const form = useProfileFormRepository(scope);
	const save = useRequestStatusRepository(scope, "save");

	useEffect(() => () => void scopes.end(scope), [scopes, scope]);

	const toSave = me ? nameToSave(me, form) : null;
	return {
		viewModel: me
			? {
					signedIn: true as const,
					name: me.user.display_name,
					typedName: displayNameOf(me, form),
					handle: translate("actor.handle", { handle: me.user.handle }),
					email: me.user.email,
					initials: initialsOf(me.user.display_name),
					problem: form?.problem?.hint ?? null,
					saving: save === "pending",
					canSave: toSave !== null && save !== "pending",
				}
			: { signedIn: false as const },
		handlers: {
			onNameChange: (event: ChangeEvent<HTMLInputElement>) =>
				void service.changeProfileForm(scope, { displayName: event.target.value, problem: null }),
			onSubmit: (event: FormEvent<HTMLFormElement>) => {
				event.preventDefault();
				if (me && toSave !== null && save !== "pending") {
					void scopes.track(scope, "save", async () => {
						const result = await actions.request(
							"session.setName",
							contextOf(toSetNameContext(toSave, me)),
						);
						if (result.ok) {
							await service.changeProfileForm(scope, { problem: null });
						} else {
							const problem = problemOf(
								result.failure.code,
								result.failure.hint,
								result.failure.title,
							);
							if (result.failure.code === "user_version_mismatch") {
								// Someone changed your profile since you read it: read it again, and say so.
								await service.loadMe();
								await service.changeProfileForm(scope, { displayName: undefined, problem });
							} else {
								await service.changeProfileForm(scope, { problem });
							}
						}
						return result;
					});
				}
			},
		},
	};
}
