import { translate } from "@/core/i18n/translate";
import { Button } from "@/shared/ui/button";
import { Card } from "@/shared/ui/card";
import { useDevLogin } from "../use-cases/use-dev-login.use-case";

const inputClass =
	"rounded-control border border-line bg-surface px-3 py-1.5 text-sm focus-visible:outline-2 focus-visible:outline-focus";

export function DevLoginView() {
	const { viewModel, handlers } = useDevLogin();
	return (
		<Card aria-labelledby="dev-login-title" className="flex w-full max-w-sm flex-col gap-4">
			<header className="flex flex-col gap-1">
				<h1 id="dev-login-title" className="font-semibold text-xl">
					{translate("session.title")}
				</h1>
				<p className="text-ink-muted text-sm">{translate("session.devDescription")}</p>
			</header>
			<form className="flex flex-col gap-3" onSubmit={handlers.onSubmit}>
				<label className="flex flex-col gap-1 text-sm">
					<span className="font-medium">{translate("session.email")}</span>
					<input
						className={inputClass}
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
					<input
						className={inputClass}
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
		</Card>
	);
}
