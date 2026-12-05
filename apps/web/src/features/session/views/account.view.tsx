import { translate } from "@/core/i18n/translate";
import { Icon } from "@/shared/ui/icon";
import { Menu } from "@/shared/ui/menu";
import { useAccount } from "../use-cases/use-account.use-case";

/** The profile row at the sidebar's foot: who you are, and a menu with Settings and Sign out (#283). */
export function AccountView() {
	const { viewModel, handlers } = useAccount();
	if (!viewModel.signedIn) {
		return null;
	}
	return (
		<section aria-label={translate("session.account")} className="text-sm">
			<Menu
				trigger={
					<button
						type="button"
						aria-label={translate("session.menu")}
						className="flex w-full items-center justify-between gap-2 rounded-control px-2 py-1 text-left hover:bg-hover focus-visible:outline-2 focus-visible:outline-focus"
					>
						<span className="flex min-w-0 flex-col">
							<span className="truncate font-medium">{viewModel.name}</span>
							<span className="truncate text-ink-muted text-xs">{viewModel.handle}</span>
						</span>
						<Icon name="chevrons" className="text-ink-muted" />
					</button>
				}
				items={[
					{
						id: "settings",
						label: translate("session.settings"),
						keys: viewModel.settingsKeys,
						onSelect: handlers.onOpenSettings,
					},
					{
						id: "signOut",
						label: translate("session.signOut"),
						onSelect: handlers.onSignOut,
					},
				]}
			/>
		</section>
	);
}
