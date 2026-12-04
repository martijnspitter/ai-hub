import { translate } from "@/core/i18n/translate";
import { Button } from "@/shared/ui/button";
import { Input } from "@/shared/ui/input";
import { useDevLogin } from "../use-cases/use-dev-login.use-case";

/** Dev login (dev mode only): an email and, for new people, a display name. Part of the login screen. */
export function DevLoginView() {
	const { viewModel, handlers } = useDevLogin();
	return (
		<div className="flex flex-col gap-3">
			<p className="text-ink-muted text-sm">{translate("session.devDescription")}</p>
			<form className="flex flex-col gap-3" onSubmit={handlers.onSubmit}>
				<label className="flex flex-col gap-1 text-sm">
					<span className="font-medium">{translate("session.email")}</span>
					<Input
						type="email"
						name="email"
						autoComplete="email"
						required
						value={viewModel.email}
						onChange={handlers.onEmailChange}
					/>
				</label>
				<label className="flex flex-col gap-1 text-sm">
					<span className="font-medium">{translate("session.displayName")}</span>
					<Input
						type="text"
						name="display_name"
						autoComplete="name"
						value={viewModel.displayName}
						onChange={handlers.onDisplayNameChange}
					/>
					<span className="text-ink-muted text-xs">{translate("session.displayNameHint")}</span>
				</label>
				<Button type="submit" variant="primary" disabled={!viewModel.canSubmit}>
					{viewModel.submitting ? translate("session.signingIn") : translate("session.signIn")}
				</Button>
			</form>
		</div>
	);
}
