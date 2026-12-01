import { type ChangeEvent, type FormEvent, useState } from "react";
import { useInjected } from "@/core/di/use-injected";
import { SessionServiceToken } from "../services/session.service";

/** The dev login form (ADR-0011): an email and, for new people, a display name. No password. */
export function useDevLogin() {
	const service = useInjected(SessionServiceToken);
	const [email, setEmail] = useState("");
	const [displayName, setDisplayName] = useState("");
	const [submitting, setSubmitting] = useState(false);

	const onSubmit = async (event: FormEvent<HTMLFormElement>) => {
		event.preventDefault();
		if (submitting) {
			return;
		}
		setSubmitting(true);
		const result = await service.signIn({ email, displayName });
		// On success the session gate swaps this screen for the app.
		if (!result.ok) {
			setSubmitting(false);
		}
	};

	return {
		viewModel: {
			email,
			displayName,
			submitting,
			canSubmit: email.trim() !== "" && !submitting,
		},
		handlers: {
			onEmailChange: (event: ChangeEvent<HTMLInputElement>) => setEmail(event.target.value),
			onDisplayNameChange: (event: ChangeEvent<HTMLInputElement>) =>
				setDisplayName(event.target.value),
			onSubmit,
		},
	};
}
