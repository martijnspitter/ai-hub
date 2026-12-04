import type { ReactNode } from "react";
import { translate } from "@/core/i18n/translate";
import { paths } from "@/shared/lib/paths";
import { Badge } from "@/shared/ui/badge";
import { CommandLink } from "@/shared/ui/command-link";
import { Icon } from "@/shared/ui/icon";
import { NavSection } from "@/shared/ui/nav-section";
import { type NavEntryViewModel, useChatNav } from "../use-cases/use-chat-nav.use-case";
import { SpaceLinkView } from "./space-link.view";

const entryClass =
	"flex min-w-0 flex-1 items-center justify-between gap-2 rounded-control px-2 py-1 text-ink-muted hover:bg-hover hover:text-ink";
const active = "bg-selected font-medium text-ink";
const allClass = "rounded-control px-2 py-1 text-ink-muted text-xs hover:bg-hover hover:text-ink";

function Row({
	entry,
	children,
	onToggleStar,
}: {
	entry: NavEntryViewModel;
	children: ReactNode;
	onToggleStar: (spaceId: string) => void;
}) {
	return (
		<li className="group flex items-center">
			{children}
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
		</li>
	);
}

function Unread({ count }: { count: number }) {
	return count > 0 ? (
		<Badge tone="accent" aria-label={translate("chat.unread", { count })}>
			{count}
		</Badge>
	) : null;
}

/** The sidebar's conversations: direct and channels, each starred and unread only, the rest behind "All …". */
export function ChatNavView() {
	const { viewModel, handlers } = useChatNav();
	return (
		<nav aria-label={translate("chat.nav")} className="flex flex-col gap-4">
			<NavSection
				title={translate("nav.direct")}
				foldLabel={translate("nav.fold", { section: translate("nav.direct") })}
				folded={viewModel.direct.folded}
				onToggle={() => handlers.onToggleSection("direct")}
				action={
					<CommandLink
						href={paths.direct}
						className="text-accent-strong text-xs hover:underline"
						aria-label={translate("chat.new.label")}
					>
						{translate("chat.new.short")}
					</CommandLink>
				}
			>
				<ul className="flex flex-col gap-0.5">
					{viewModel.direct.entries.map((conversation) => (
						<Row
							key={conversation.spaceId}
							entry={conversation}
							onToggleStar={handlers.onToggleStar}
						>
							<SpaceLinkView
								link={{ kind: "direct", conversationId: conversation.spaceId }}
								className={entryClass}
								activeClassName={active}
							>
								<span className="truncate">{conversation.label}</span>
								<Unread count={conversation.unread} />
							</SpaceLinkView>
						</Row>
					))}
				</ul>
				<CommandLink href={paths.direct} className={allClass}>
					{translate("nav.allDirect", { count: viewModel.direct.total })}
				</CommandLink>
			</NavSection>
			<NavSection
				title={translate("nav.channels")}
				foldLabel={translate("nav.fold", { section: translate("nav.channels") })}
				folded={viewModel.channels.folded}
				onToggle={() => handlers.onToggleSection("channels")}
			>
				<ul className="flex flex-col gap-0.5">
					{viewModel.channels.entries.map((channel) => (
						<Row key={channel.spaceId} entry={channel} onToggleStar={handlers.onToggleStar}>
							<SpaceLinkView
								link={{ kind: "channel", channel: channel.name }}
								className={entryClass}
								activeClassName={active}
							>
								<span className="truncate">{channel.label}</span>
								<Unread count={channel.unread} />
							</SpaceLinkView>
						</Row>
					))}
				</ul>
				<CommandLink href={paths.channels} className={allClass}>
					{translate("nav.allChannels", { count: viewModel.channels.total })}
				</CommandLink>
			</NavSection>
		</nav>
	);
}
