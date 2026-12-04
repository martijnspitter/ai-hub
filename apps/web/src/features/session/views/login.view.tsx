import { translate } from "@/core/i18n/translate";
import { Button } from "@/shared/ui/button";
import { Card } from "@/shared/ui/card";
import { Logo } from "@/shared/ui/logo";
import { useLogin } from "../use-cases/use-login.use-case";
import { DevLoginView } from "./dev-login.view";

/** The login screen: "Sign in with Google" when the hub has it, the dev login form in dev mode. */
export function LoginView() {
	const { viewModel, handlers } = useLogin();
	return (
		<Card aria-labelledby="login-title" className="flex w-full max-w-sm flex-col gap-4">
			<Logo name={translate("app.name")} />
			<h1 id="login-title" className="font-semibold text-xl">
				{translate("session.title")}
			</h1>
			{viewModel.status === "loading" && (
				<p className="text-ink-muted text-sm">{translate("session.loadingProviders")}</p>
			)}
			{viewModel.status === "failed" && (
				<div className="flex flex-col items-start gap-3">
					<p className="text-danger text-sm">{translate("session.providersFailed")}</p>
					<Button onClick={handlers.onRetry}>{translate("common.retry")}</Button>
				</div>
			)}
			{viewModel.google && (
				<Button asChild variant="primary">
					<a href={viewModel.googleSignInUrl}>{translate("session.signInWithGoogle")}</a>
				</Button>
			)}
			{viewModel.both && (
				<p className="text-center text-ink-muted text-xs">{translate("session.or")}</p>
			)}
			{viewModel.dev && <DevLoginView />}
			{viewModel.none && (
				<p className="text-ink-muted text-sm">{translate("session.noProviders")}</p>
			)}
		</Card>
	);
}
