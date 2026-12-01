import type { ReactNode } from "react";
import { translate } from "@/core/i18n/translate";
import { NoticesView } from "@/features/notices";
import { Button } from "@/shared/ui/button";
import { useSessionGate } from "../use-cases/use-session-gate.use-case";
import { DevLoginView } from "./dev-login.view";

/** Renders the app only for a signed-in browser; otherwise the login screen. */
export function SessionGateView({ children }: { children: ReactNode }) {
	const { viewModel, handlers } = useSessionGate();
	if (viewModel.status === "signedIn") {
		return children;
	}
	return (
		<main className="grid min-h-dvh place-items-center p-8">
			{viewModel.status === "loading" && (
				<p className="text-ink-muted">{translate("session.loading")}</p>
			)}
			{viewModel.status === "failed" && (
				<div className="flex flex-col items-center gap-3">
					<p className="text-danger">{translate("session.failed")}</p>
					<Button onClick={handlers.onRetry}>{translate("common.retry")}</Button>
				</div>
			)}
			{viewModel.status === "signedOut" && <DevLoginView />}
			<NoticesView />
		</main>
	);
}
