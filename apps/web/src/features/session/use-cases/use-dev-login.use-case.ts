import { type ChangeEvent, type FormEvent, useEffect, useId } from "react";
import { contextOf } from "@/core/actions/action";
import { useInjected } from "@/core/di/use-injected";
import { useRequestStatusRepository } from "@/core/repositories/use-request-status.repository";
import { ActionServiceToken } from "@/core/services/action.service";
import { ViewScopeServiceToken } from "@/core/services/view-scope.service";
import { useDevLoginRepository } from "../repositories/use-dev-login.repository";
import { SessionServiceToken } from "../services/session.service";

/** The dev login form (ADR-0011): an email and, for new people, a display name. No password. */
export function useDevLogin() {
	const service = useInjected(SessionServiceToken);
	const actions = useInjected(ActionServiceToken);
	const scopes = useInjected(ViewScopeServiceToken);
	const scope = useId();
	const { email, displayName } = useDevLoginRepository(scope);
	const signIn = useRequestStatusRepository(scope, "signIn");
	// On success the session gate swaps this screen for the app, so the form stays disabled.
	const submitting = signIn === "pending" || signIn === "done";

	useEffect(() => () => void scopes.end(scope), [scopes, scope]);

	return {
		viewModel: {
			email,
			displayName,
			submitting,
			canSubmit: email.trim() !== "" && !submitting,
		},
		handlers: {
			onEmailChange: (event: ChangeEvent<HTMLInputElement>) =>
				void service.changeDevLogin(scope, { email: event.target.value }),
			onDisplayNameChange: (event: ChangeEvent<HTMLInputElement>) =>
				void service.changeDevLogin(scope, { displayName: event.target.value }),
			onSubmit: (event: FormEvent<HTMLFormElement>) => {
				event.preventDefault();
				if (!submitting) {
					// Signing in is the action; the bootstrap that follows is a read of the new session.
					void scopes.track(scope, "signIn", async () => {
						const created = await actions.request(
							"session.devSignIn",
							contextOf({ email: email.trim(), displayName: displayName.trim() }),
						);
						return created.ok ? service.restore() : created;
					});
				}
			},
		},
	};
}
