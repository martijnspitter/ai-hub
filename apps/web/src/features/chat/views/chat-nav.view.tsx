import { translate } from "@/core/i18n/translate";
import { paths } from "@/shared/lib/paths";
import { Badge } from "@/shared/ui/badge";
import { CommandLink } from "@/shared/ui/command-link";
import { useChatNav } from "../use-cases/use-chat-nav.use-case";
import { SpaceLinkView } from "./space-link.view";

const entry =
	"flex items-center justify-between gap-2 rounded-control px-3 py-1.5 text-ink-muted text-sm hover:bg-surface-sunken hover:text-ink";
const active = "bg-accent-soft font-medium text-ink";

function Unread({ count }: { count: number }) {
	return count > 0 ? (
		<Badge tone="accent" aria-label={translate("chat.unread", { count })}>
			{count}
		</Badge>
	) : null;
}

/** The sidebar's conversations: your agent first, then your direct conversations, then the channels. */
export function ChatNavView() {
	const { viewModel, handlers } = useChatNav();
	return (
		<nav aria-label={translate("chat.nav")} className="flex flex-col gap-4">
			<section className="flex flex-col gap-0.5">
				<header className="flex items-center justify-between px-3">
					<h2 className="font-medium text-ink-muted text-xs uppercase">
						{translate("nav.direct")}
					</h2>
					<CommandLink
						href={paths.direct}
						className="text-accent-strong text-xs hover:underline"
						aria-label={translate("chat.new.label")}
					>
						{translate("chat.new.short")}
					</CommandLink>
				</header>
				<SpaceLinkView
					link={{ kind: "self" }}
					className={entry}
					activeClassName={active}
					onClick={() => handlers.onOpen(viewModel.self.spaceId)}
				>
					<span className="truncate">{viewModel.self.label}</span>
					<Unread count={viewModel.self.unread} />
				</SpaceLinkView>
				{viewModel.direct.map((conversation) => (
					<SpaceLinkView
						key={conversation.spaceId}
						link={{ kind: "direct", conversationId: conversation.spaceId }}
						className={entry}
						activeClassName={active}
						onClick={() => handlers.onOpen(conversation.spaceId)}
					>
						<span className="truncate">{conversation.label}</span>
						<Unread count={conversation.unread} />
					</SpaceLinkView>
				))}
			</section>
			<section className="flex flex-col gap-0.5">
				<header className="flex items-center justify-between px-3">
					<h2 className="font-medium text-ink-muted text-xs uppercase">
						{translate("nav.channels")}
					</h2>
					<CommandLink href={paths.channels} className="text-accent-strong text-xs hover:underline">
						{translate("chat.browse")}
					</CommandLink>
				</header>
				{viewModel.channels.map((channel) => (
					<SpaceLinkView
						key={channel.spaceId}
						link={{ kind: "channel", channel: channel.name }}
						className={entry}
						activeClassName={active}
						onClick={() => handlers.onOpen(channel.spaceId)}
					>
						<span className="truncate">{channel.label}</span>
						<Unread count={channel.unread} />
					</SpaceLinkView>
				))}
			</section>
		</nav>
	);
}
