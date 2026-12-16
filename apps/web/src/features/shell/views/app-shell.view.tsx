import { Outlet } from "@tanstack/react-router";
import { translate } from "@/core/i18n/translate";
import { PendingAnswersView } from "@/features/asks";
import { ChatNavView, MeNavView } from "@/features/chat";
import { KeyboardSystemView } from "@/features/command-centre";
import { InboxNavView } from "@/features/inbox";
import { NoticesView } from "@/features/notices";
import { NotificationDeliveryView } from "@/features/notifications";
import { GetStartedNavView } from "@/features/onboarding";
import { MentionDirectoryView } from "@/features/profiles";
import { ScheduledNavView } from "@/features/scheduled-messages";
import { DevBadgeView, VersionNoticeView } from "@/features/server-info";
import { AccountView } from "@/features/session";
import { SettingsSidebarView } from "@/features/settings";
import { VisualizationViewerView } from "@/features/visualization";
import { StopConfirmationView, SwarmsNavView } from "@/features/work";
import { cx } from "@/shared/lib/cx";
import { Badge } from "@/shared/ui/badge";
import { CommandLink } from "@/shared/ui/command-link";
import { Dialog } from "@/shared/ui/dialog";
import { Icon } from "@/shared/ui/icon";
import { KeyCaps } from "@/shared/ui/key-caps";
import { Logo } from "@/shared/ui/logo";
import { type NavLevel, NavRow, navRowControl } from "@/shared/ui/nav-row";
import { ScrollArea, scrollSurfaceClass } from "@/shared/ui/scroll-area";
import type { NavPlaceViewModel } from "../types/shell.types";
import { useAppShell } from "../use-cases/use-app-shell.use-case";

function PlaceLink({
	place,
	exact,
	level = 0,
}: {
	place: NavPlaceViewModel;
	exact?: boolean;
	level?: NavLevel;
}) {
	return (
		<NavRow level={level} lead={<Icon name={place.icon} />}>
			<CommandLink href={place.to} className={navRowControl} exact={exact ?? false}>
				{place.label}
			</CommandLink>
		</NavRow>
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
						<header className="flex flex-wrap items-center justify-between gap-x-2 gap-y-1 px-2">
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
							<ScheduledNavView />
							<PlaceLink place={viewModel.places.work} exact />
							<GetStartedNavView />
							<MeNavView />
							<PlaceLink place={viewModel.places.sessions} level={1} />
							<SwarmsNavView />
						</nav>
					</div>
					<ScrollArea className="flex-1" viewportClassName="flex flex-col gap-5">
						<ChatNavView />
						<nav aria-label={translate("nav.places")} className="flex flex-col gap-0.5">
							<PlaceLink place={viewModel.places.agents} />
						</nav>
					</ScrollArea>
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
	// The frame never moves (#754): the root clips (not `hidden`, which script can still scroll) and is the containing block
	// of everything positioned in it; only the page in <main> scrolls, through its ScrollArea.
	const frame = "relative overflow-clip overscroll-none bg-sidebar";
	let rootClass = cx("grid h-dvh grid-cols-[var(--size-sidebar)_1fr]", frame);
	if (narrow) {
		rootClass = cx("flex h-(--app-height,100dvh) flex-col", frame);
	} else if (threadOpen) {
		rootClass = cx("grid h-dvh grid-cols-1 lg:grid-cols-[var(--size-sidebar)_1fr]", frame);
	}
	let mainClass = "m-2 ml-0 rounded-panel border border-line";
	if (narrow) {
		mainClass = "flex-1";
	} else if (threadOpen) {
		mainClass = "lg:m-2 lg:ml-0 lg:rounded-panel lg:border lg:border-line";
	}
	let pagePadding = "p-6";
	if (threadOpen) {
		pagePadding = "";
	} else if (narrow) {
		pagePadding = "p-4";
	}
	const asideClass = cx(
		"min-h-0 flex-col gap-5 overflow-clip bg-sidebar px-2 py-3",
		scrollSurfaceClass.sidebar,
		threadOpen ? "hidden lg:flex" : "flex",
	);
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
				<main className={cx("flex min-h-0 min-w-0 flex-col overflow-clip bg-surface", mainClass)}>
					{/* An open thread scrolls its own parts (the messages, the Overview); every other page scrolls here. `min-w-0`:
					    `clip` is no scroll container, so the grid would otherwise widen the column to the widest line (a code block). */}
					<ScrollArea
						axis={threadOpen ? "none" : "y"}
						className="flex-1"
						viewportClassName={pagePadding}
					>
						<Outlet />
					</ScrollArea>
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
				className="flex min-h-0 flex-1 flex-col gap-5 overflow-clip px-2 py-3 pt-12"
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
