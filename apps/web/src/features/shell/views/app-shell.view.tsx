import { Outlet } from "@tanstack/react-router";
import { translate } from "@/core/i18n/translate";
import { ChannelPickerView, ChatNavView, DirectPickerView, MeNavView } from "@/features/chat";
import { KeyboardSystemView } from "@/features/command-centre";
import { InboxNavView, PendingAnswersView } from "@/features/inbox";
import { NoticesView } from "@/features/notices";
import { NotificationDeliveryView } from "@/features/notifications";
import { GetStartedNavView } from "@/features/onboarding";
import { DevBadgeView, VersionNoticeView } from "@/features/server-info";
import { AccountView } from "@/features/session";
import { SettingsSidebarView } from "@/features/settings";
import { SwarmsNavView } from "@/features/work";
import { Badge } from "@/shared/ui/badge";
import { CommandLink } from "@/shared/ui/command-link";
import { Icon } from "@/shared/ui/icon";
import { KeyCaps } from "@/shared/ui/key-caps";
import { Logo } from "@/shared/ui/logo";
import type { NavPlaceViewModel } from "../types/shell.types";
import { useAppShell } from "../use-cases/use-app-shell.use-case";

function PlaceLink({ place, exact }: { place: NavPlaceViewModel; exact?: boolean }) {
	return (
		<CommandLink
			href={place.to}
			className="flex items-center gap-2 rounded-control px-2 py-1 text-ink-muted hover:bg-hover hover:text-ink"
			exact={exact ?? false}
			activeClassName="bg-selected font-medium text-ink"
		>
			<Icon name={place.icon} />
			{place.label}
		</CommandLink>
	);
}

export function AppShellView() {
	const { viewModel, handlers } = useAppShell();
	return (
		<div
			className={
				viewModel.threadOpen
					? "grid h-dvh grid-cols-1 bg-sidebar lg:grid-cols-[var(--size-sidebar)_1fr]"
					: "grid h-dvh grid-cols-[var(--size-sidebar)_1fr] bg-sidebar"
			}
		>
			<aside
				className={
					viewModel.threadOpen
						? "hidden min-h-0 flex-col gap-5 overflow-hidden bg-sidebar px-2 py-3 lg:flex"
						: "flex min-h-0 flex-col gap-5 overflow-hidden bg-sidebar px-2 py-3"
				}
			>
				{viewModel.settingsOpen ? (
					<SettingsSidebarView />
				) : (
					<>
						{/* The head (search, inbox, my agent) stays put; the conversations below scroll (#282). */}
						<div className="flex shrink-0 flex-col gap-5">
							<header className="flex items-center justify-between gap-2 px-2">
								<span className="flex items-center gap-2">
									<Logo name={translate("app.name")} />
									<DevBadgeView />
								</span>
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
									className="flex flex-1 items-center justify-between rounded-control border border-line bg-surface px-2 py-1 text-ink-muted text-sm hover:bg-hover"
								>
									<span className="flex items-center gap-2">
										<Icon name="search" />
										{translate("shell.commandCentre")}
									</span>
									<KeyCaps keys={viewModel.commandCentreKeys} />
								</button>
								<button
									type="button"
									aria-label={translate("shell.keyboardHelp")}
									onClick={handlers.onOpenKeyboardHelp}
									className="rounded-control border border-line bg-surface px-2 py-1 text-ink-muted text-sm hover:bg-hover"
								>
									{translate("shell.keyboardHelp.short")}
								</button>
							</div>
							<nav aria-label={translate("nav.label")} className="flex flex-col gap-0.5">
								<InboxNavView />
								<PlaceLink place={viewModel.places.work} exact />
								<GetStartedNavView />
								<MeNavView />
								<div className="ml-4 flex flex-col gap-0.5">
									<PlaceLink place={viewModel.places.sessions} />
									<SwarmsNavView />
								</div>
							</nav>
						</div>
						<div className="flex min-h-0 flex-1 flex-col gap-5 overflow-y-auto">
							<ChatNavView />
							<nav aria-label={translate("nav.places")} className="flex flex-col gap-0.5">
								<PlaceLink place={viewModel.places.agents} />
							</nav>
						</div>
						<div className="shrink-0">
							<AccountView />
						</div>
					</>
				)}
			</aside>
			<main
				className={
					viewModel.threadOpen
						? "min-h-0 overflow-hidden bg-surface lg:m-2 lg:ml-0 lg:rounded-panel lg:border lg:border-line"
						: "m-2 ml-0 min-h-0 overflow-auto rounded-panel border border-line bg-surface p-6"
				}
			>
				<Outlet />
			</main>
			{viewModel.picker === "direct" && <DirectPickerView />}
			{viewModel.picker === "channels" && <ChannelPickerView />}
			<NoticesView
				leading={
					<>
						<PendingAnswersView />
						<VersionNoticeView />
					</>
				}
			/>
			<NotificationDeliveryView />
			<KeyboardSystemView />
		</div>
	);
}
