import { Outlet } from "@tanstack/react-router";
import { translate } from "@/core/i18n/translate";
import { ChatNavView } from "@/features/chat";
import { KeyboardSystemView } from "@/features/command-centre";
import { InboxNavView } from "@/features/inbox";
import { NoticesView } from "@/features/notices";
import { NotificationsToggleView } from "@/features/notifications";
import { ServerInfoView } from "@/features/server-info";
import { AccountView } from "@/features/session";
import { Badge } from "@/shared/ui/badge";
import { CommandLink } from "@/shared/ui/command-link";
import { KeyCaps } from "@/shared/ui/key-caps";
import { useAppShell } from "../use-cases/use-app-shell.use-case";

export function AppShellView() {
	const { viewModel, handlers } = useAppShell();
	return (
		<div
			className={
				viewModel.threadOpen
					? "grid h-dvh grid-cols-1 lg:grid-cols-[16rem_1fr]"
					: "grid h-dvh grid-cols-[16rem_1fr]"
			}
		>
			<aside
				className={
					viewModel.threadOpen
						? "hidden min-h-0 flex-col gap-6 overflow-y-auto border-line border-r bg-surface p-4 lg:flex"
						: "flex min-h-0 flex-col gap-6 overflow-y-auto border-line border-r bg-surface p-4"
				}
			>
				<header className="flex items-center justify-between gap-2">
					<span className="font-semibold text-lg">{translate("app.name")}</span>
					<Badge
						role="status"
						tone={viewModel.connection.tone}
						aria-label={translate("connection.label")}
					>
						{viewModel.connection.label}
					</Badge>
				</header>
				<div className="flex gap-2">
					<button
						type="button"
						onClick={handlers.onOpenCommandCentre}
						className="flex flex-1 items-center justify-between rounded-control border border-line px-3 py-1.5 text-ink-muted text-sm hover:bg-surface-sunken"
					>
						{translate("shell.commandCentre")}
						<KeyCaps keys={viewModel.commandCentreKeys} />
					</button>
					<button
						type="button"
						aria-label={translate("shell.keyboardHelp")}
						onClick={handlers.onOpenKeyboardHelp}
						className="rounded-control border border-line px-2.5 py-1.5 text-ink-muted text-sm hover:bg-surface-sunken"
					>
						{translate("shell.keyboardHelp.short")}
					</button>
				</div>
				<InboxNavView />
				<ChatNavView />
				<nav aria-label={translate("nav.label")}>
					<ul className="flex flex-col gap-0.5">
						{viewModel.levels.map((level) => (
							<li key={level.to}>
								<CommandLink
									href={level.to}
									className="flex items-center justify-between rounded-control px-3 py-1.5 text-ink-muted text-sm hover:bg-surface-sunken hover:text-ink"
									exact
									activeClassName="bg-accent-soft font-medium text-ink"
								>
									{level.label}
									{level.later && <Badge>{translate("nav.later")}</Badge>}
								</CommandLink>
							</li>
						))}
					</ul>
				</nav>
				<div className="mt-auto flex flex-col gap-4">
					<NotificationsToggleView />
					<AccountView />
					<ServerInfoView />
				</div>
			</aside>
			<main
				className={viewModel.threadOpen ? "min-h-0 overflow-hidden" : "min-h-0 overflow-auto p-6"}
			>
				<Outlet />
			</main>
			<NoticesView />
			<KeyboardSystemView />
		</div>
	);
}
