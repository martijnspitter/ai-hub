import { Fragment, type ReactNode } from "react";
import { translate } from "@/core/i18n/translate";
import { ChannelFoldToggleView, ChannelThreadsView } from "@/features/channel-threads";
import { NotifyMenuView } from "@/features/notifications";
import { Badge } from "@/shared/ui/badge";
import { Icon } from "@/shared/ui/icon";
import { type NavLevel, NavRow, navRowControl } from "@/shared/ui/nav-row";
import { NavSection } from "@/shared/ui/nav-section";
import { Selectable } from "@/shared/ui/selectable";
import { type NavEntryViewModel, useChatNav } from "../use-cases/use-chat-nav.use-case";
import { SpaceLinkView } from "./space-link.view";

type ChatNav = ReturnType<typeof useChatNav>;

const actionClass =
	"rounded-control px-1 font-medium text-accent-strong text-sm hover:underline focus-visible:outline-2 focus-visible:outline-focus";

const labelClass = (entry: NavEntryViewModel) =>
	entry.unread > 0 ? "truncate font-semibold text-ink" : "truncate";

function Row({
	entry,
	children,
	selection,
	lead,
	level,
	onToggleStar,
	onToggleMute,
	onToggleFollow,
}: {
	entry: NavEntryViewModel;
	children: ReactNode;
	/** The sidebar's keyboard selection (`j`/`k`, #553). */
	selection: { selectedId: string | null; onSelect: (id: string) => void };
	/** What comes before the link: a channel's fold chevron. */
	lead?: ReactNode;
	level: NavLevel;
	onToggleStar: (spaceId: string) => void;
	onToggleMute?: ((spaceId: string, notify: string) => void) | undefined;
	onToggleFollow?: ((spaceId: string, notify: string) => void) | undefined;
}) {
	return (
		<Selectable
			selected={selection.selectedId === entry.spaceId}
			onSelect={() => selection.onSelect(entry.spaceId)}
			className="group"
		>
			<NavRow
				level={level}
				lead={lead}
				trail={
					<>
						{entry.notify && onToggleMute && onToggleFollow && (
							<NotifyMenuView
								notify={entry.notify}
								onToggleMute={() => onToggleMute(entry.spaceId, entry.notifyMode)}
								onToggleFollow={() => onToggleFollow(entry.spaceId, entry.notifyMode)}
								revealOnHover={!entry.notifyMark}
							/>
						)}
						<button
							type="button"
							aria-label={entry.starLabel}
							aria-pressed={entry.starred}
							onClick={() => onToggleStar(entry.spaceId)}
							className={
								entry.starred
									? "rounded-control p-1 text-accent-strong focus-visible:outline-2 focus-visible:outline-focus"
									: "rounded-control p-1 text-ink-muted opacity-0 hover:text-ink focus-visible:opacity-100 focus-visible:outline-2 focus-visible:outline-focus group-hover:opacity-100"
							}
						>
							<Icon name="star" className={entry.starred ? "size-3 fill-current" : "size-3"} />
						</button>
					</>
				}
			>
				{children}
			</NavRow>
		</Selectable>
	);
}

function Unread({ count, dot }: { count: number; dot: boolean }) {
	if (dot) {
		return (
			<span
				role="img"
				aria-label={translate("chat.mentioned")}
				title={translate("chat.mentioned")}
				className="size-2 shrink-0 rounded-full bg-accent"
			/>
		);
	}
	return count > 0 ? (
		<Badge tone="accent" aria-label={translate("chat.unread", { count })}>
			{count}
		</Badge>
	) : null;
}

/** A channel (with its fold chevron, menu and threads) or a direct conversation: the same row in every section. */
function SpaceRow({ entry, nav }: { entry: NavEntryViewModel; nav: ChatNav }) {
	const { viewModel, handlers } = nav;
	const selection = { selectedId: viewModel.selectedId, onSelect: handlers.onSelect };
	const channel = entry.name !== "";
	return (
		<Fragment>
			<Row
				entry={entry}
				level={1}
				selection={selection}
				lead={channel ? <ChannelFoldToggleView channel={entry} /> : undefined}
				onToggleStar={handlers.onToggleStar}
				onToggleMute={channel ? handlers.onToggleMute : undefined}
				onToggleFollow={channel ? handlers.onToggleFollow : undefined}
			>
				<SpaceLinkView
					link={
						channel
							? { kind: "channel", channel: entry.name }
							: { kind: "direct", conversationId: entry.spaceId }
					}
					className={navRowControl}
				>
					<span className={labelClass(entry)}>{entry.label}</span>
					<Unread count={entry.unread} dot={entry.dot} />
				</SpaceLinkView>
			</Row>
			{channel && (
				<ChannelThreadsView
					channel={entry}
					selectedId={viewModel.selectedId}
					onSelect={handlers.onSelect}
				/>
			)}
		</Fragment>
	);
}

/** One section of spaces (Starred, Direct, Channels): the same rows, its own heading, fold and action. */
function SpaceSection({
	section,
	title,
	nav,
	action,
}: {
	section: "starred" | "direct" | "channels";
	title: string;
	nav: ChatNav;
	action?: ReactNode;
}) {
	const { entries, folded } = nav.viewModel[section];
	return (
		<NavSection
			title={title}
			foldLabel={translate("nav.fold", { section: title })}
			folded={folded}
			onToggle={() => nav.handlers.onToggleSection(section)}
			action={action}
		>
			<ul className="flex flex-col gap-0.5">
				{entries.map((space) => (
					<SpaceRow key={space.spaceId} entry={space} nav={nav} />
				))}
			</ul>
		</NavSection>
	);
}

/** The sidebar's conversations: the starred ones, the latest direct ones and every channel you are in; "New" and "+" open the pickers. */
export function ChatNavView() {
	const nav = useChatNav();
	const { viewModel, handlers } = nav;
	return (
		<nav
			aria-label={translate("chat.nav")}
			className="flex flex-col gap-4"
			onBlur={(event) => {
				// Focus left the sidebar's conversations: the keyboard selection ends with it.
				if (!event.currentTarget.contains(event.relatedTarget)) {
					handlers.onLeave();
				}
			}}
		>
			{viewModel.starred.entries.length > 0 && (
				<SpaceSection section="starred" title={translate("nav.starred")} nav={nav} />
			)}
			<SpaceSection
				section="direct"
				title={translate("nav.direct")}
				nav={nav}
				action={
					<button
						type="button"
						onClick={handlers.onNewConversation}
						className={actionClass}
						aria-label={translate("chat.new.label")}
					>
						{translate("chat.new.short")}
					</button>
				}
			/>
			<SpaceSection
				section="channels"
				title={translate("nav.channels")}
				nav={nav}
				action={
					<button
						type="button"
						onClick={handlers.onBrowseChannels}
						className={actionClass}
						aria-label={translate("channels.browse")}
					>
						{translate("channels.browse.short")}
					</button>
				}
			/>
		</nav>
	);
}
