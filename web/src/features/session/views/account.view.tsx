import { translate } from "@/core/i18n/translate";
import { Button } from "@/shared/ui/button";
import { useAccount } from "../use-cases/use-account.use-case";

export function AccountView() {
	const { viewModel, handlers } = useAccount();
	if (!viewModel.signedIn) {
		return null;
	}
	return (
		<section
			aria-label={translate("session.account")}
			className="flex items-center justify-between gap-2 text-sm"
		>
			<div className="flex min-w-0 flex-col">
				<span className="truncate font-medium">{viewModel.name}</span>
				<span className="truncate text-ink-muted text-xs">{viewModel.handle}</span>
			</div>
			<Button variant="ghost" className="px-2 py-0.5 text-xs" onClick={handlers.onSignOut}>
				{translate("session.signOut")}
			</Button>
		</section>
	);
}
