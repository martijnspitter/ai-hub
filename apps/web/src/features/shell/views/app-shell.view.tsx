import { Outlet } from "@tanstack/react-router";
import { translate } from "@/core/i18n/translate";
import { ChatNavView, MeNavView } from "@/features/chat";
import { KeyboardSystemView } from "@/features/command-centre";
import { InboxNavView, PendingAnswersView } from "@/features/inbox";
import { NoticesView } from "@/features/notices";
import { NotificationDeliveryView } from "@/features/notifications";
import { GetStartedNavView } from "@/features/onboarding";
import { MentionDirectoryView } from "@/features/profiles";
import { DevBadgeView, VersionNoticeView } from "@/features/server-info";
import { AccountView } from "@/features/session";
import { SettingsSidebarView } from "@/features/settings";
import { VisualizationViewerView } from "@/features/visualization";
import { StopConfirmationView, SwarmsNavView } from "@/features/work";
import { Badge } from "@/shared/ui/badge";
import { CommandLink } from "@/shared/ui/command-link";
import { Dialog } from "@/shared/ui/dialog";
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

type ShellViewModel = ReturnType<typeof useAppShell>["viewModel"];
type ShellHandlers = ReturnType<typeof useAppShell>["handlers"];

/** What the sidebar holds, in the sidebar beside the page and in the drawer over it (same content, same order). */
function SidebarContent({
	viewModel,
	handlers,
}: {
	viewModel: ShellViewModel;
	handlers: ShellHandlers;
}) {
	return (
		<>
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
		</>
	);
}

/**
 * One tree for both layouts (#520). Crossing 768px (a resized window, a rotated tablet, devtools) must not remount the page:
 * every `useId()` view scope would end and drop what it held (drafts, selections, reads). So the root, `<main>` with the
 * outlet and the overlays sit at the same place in the same element types in both layouts; only the slots around them
 * (sidebar, top bar, drawer) come and go, and `null` keeps each slot's position, so React never shifts `<main>`.
 */
export function AppShellView() {
	const { viewModel, handlers } = useAppShell();
	const { narrow, threadOpen } = viewModel;
	let rootClass = "grid h-dvh grid-cols-[var(--size-sidebar)_1fr] bg-sidebar";
	if (narrow) {
		rootClass = "flex h-(--app-height,100dvh) flex-col overflow-hidden bg-sidebar";
	} else if (threadOpen) {
		rootClass = "grid h-dvh grid-cols-1 bg-sidebar lg:grid-cols-[var(--size-sidebar)_1fr]";
	}
	let mainClass = "m-2 ml-0 min-h-0 overflow-auto rounded-panel border border-line bg-surface p-6";
	if (narrow) {
		mainClass = threadOpen
			? "min-h-0 flex-1 overflow-hidden bg-surface"
			: "min-h-0 flex-1 overflow-auto bg-surface p-4";
	} else if (threadOpen) {
		mainClass =
			"min-h-0 overflow-hidden bg-surface lg:m-2 lg:ml-0 lg:rounded-panel lg:border lg:border-line";
	}
	const asideClass = threadOpen
		? "hidden min-h-0 flex-col gap-5 overflow-hidden bg-sidebar px-2 py-3 lg:flex"
		: "flex min-h-0 flex-col gap-5 overflow-hidden bg-sidebar px-2 py-3";
	return (
		<MentionDirectoryView>
			<div className={rootClass}>
				{narrow ? (
					<NarrowTopBar viewModel={viewModel} handlers={handlers} />
				) : (
					<aside className={asideClass}>
						<SidebarContent viewModel={viewModel} handlers={handlers} />
					</aside>
				)}
				<main className={mainClass}>
					<Outlet />
				</main>
				{narrow ? <NarrowDrawer viewModel={viewModel} handlers={handlers} /> : null}
				<Overlays />
			</div>
		</MentionDirectoryView>
	);
}

/** Below 768px (docs/design/04 §10a): a top bar with ☰ over one full-width page. */
function NarrowTopBar({
	viewModel,
	handlers,
}: {
	viewModel: ShellViewModel;
	handlers: ShellHandlers;
}) {
	return (
		<header className="flex h-13 shrink-0 items-center gap-1 border-line border-b px-1">
			<button
				type="button"
				aria-label={translate("shell.drawer.open")}
				onClick={handlers.onOpenDrawer}
				className="relative flex size-11 items-center justify-center rounded-control text-ink hover:bg-hover"
			>
				<Icon name="menu" className="size-5" />
				{viewModel.inboxCount > 0 && (
					<Badge
						tone="accent"
						aria-label={translate("shell.topbar.inboxCount", { count: viewModel.inboxCount })}
						className="absolute top-0.5 right-0 px-1.5"
					>
						{viewModel.inboxCount}
					</Badge>
				)}
			</button>
			<span className="flex min-w-0 flex-1 items-center gap-2 px-1">
				<Logo name={translate("app.name")} />
				<DevBadgeView />
			</span>
			<button
				type="button"
				aria-label={translate("shell.commandCentre")}
				onClick={handlers.onOpenCommandCentre}
				className="flex size-11 items-center justify-center rounded-control text-ink-muted hover:bg-hover hover:text-ink"
			>
				<Icon name="search" className="size-5" />
			</button>
		</header>
	);
}

/** The sidebar as a drawer over the page, below 768px. */
function NarrowDrawer({
	viewModel,
	handlers,
}: {
	viewModel: ShellViewModel;
	handlers: ShellHandlers;
}) {
	return (
		<Dialog
			placement="drawer"
			open={viewModel.drawerOpen}
			onOpenChange={(open) => !open && handlers.onCloseDrawer()}
			title={translate("shell.drawer.title")}
			closeLabel={translate("shell.drawer.close")}
		>
			{/* Choosing a page closes the drawer, also when it is the page already open. */}
			{/* biome-ignore lint/a11y/noStaticElementInteractions: delegation, the links inside are the controls */}
			{/* biome-ignore lint/a11y/useKeyWithClickEvents: same, a link is already keyboard-operable */}
			<div
				onClick={(event) => {
					if (event.target instanceof Element && event.target.closest("a")) {
						handlers.onCloseDrawer();
					}
				}}
				className="flex min-h-0 flex-1 flex-col gap-5 overflow-hidden px-2 py-3 pt-12"
			>
				<SidebarContent viewModel={viewModel} handlers={handlers} />
			</div>
		</Dialog>
	);
}

/** What floats over the page: notices, notifications, the command centre and keyboard help. */
function Overlays() {
	return (
		<>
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
			<StopConfirmationView />
			<VisualizationViewerView />
		</>
	);
}
