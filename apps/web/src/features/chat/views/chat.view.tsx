import { translate } from "@/core/i18n/translate";
import { AgentPresenceView } from "@/features/agent";
import { ComposerView } from "@/features/composer";
import { DiffPanelView } from "@/features/diffs";
import { NewThreadDialogView, NewThreadHeaderButtonView } from "@/features/new-thread";
import { NotifyMenuView } from "@/features/notifications";
import { SelfChatEmptyView } from "@/features/onboarding";
import { ChannelRepoTagView } from "@/features/repos";
import { SpaceStarView } from "@/features/stars";
import { ThreadCloseConfirmationView } from "@/features/thread-lifecycle";
import { ThreadSidePanelView } from "@/features/thread-overview";
import { type DiffSearch, parsePanel } from "@/shared/lib/panel";
import { paths } from "@/shared/lib/paths";
import { Badge } from "@/shared/ui/badge";
import { Button } from "@/shared/ui/button";
import { CommandLink } from "@/shared/ui/command-link";
import { ScrollArea } from "@/shared/ui/scroll-area";
import { Selectable } from "@/shared/ui/selectable";
import type { ChatSpace } from "../types/chat.types";
import { useChat } from "../use-cases/use-chat.use-case";
import { ChannelActionsView } from "./channel-actions.view";
import { ChannelMenuView } from "./channel-menu.view";
import { MessageView } from "./message.view";
import { PendingMessageView } from "./pending-message.view";
import { SpaceLinkView } from "./space-link.view";
import { ThreadView } from "./thread.view";
import { ThreadActionsView } from "./thread-actions.view";
import { ThreadListView } from "./thread-list.view";

/**
 * A channel or direct conversation. Without a thread open: its timeline, top-level messages oldest first with the
 * newest right above the composer, each starting a thread. A channel has no composer (#769): its header's New thread
 * button (and `C`) opens the form that starts one. With a thread open (#159): a compact thread list (`[` hides it)
 * and the thread filling the rest (`Esc` closes it); below `lg` the thread takes the whole screen.
 */
export function ChatView({
	space,
	threadId,
	messageId,
	panel,
	diff = {},
	archived = false,
}: {
	space: ChatSpace;
	threadId: string | null;
	/** The message to open the thread at (`?message=`). */
	messageId?: string;
	/** The side panel the URL shows (`?panel=`). */
	panel?: string;
	diff?: DiffSearch;
	/** A channel's "Archived" filter (`?archived=true`, #287): its archived threads instead of the live ones. */
	archived?: boolean;
}) {
	const { viewModel, handlers } = useChat(space, threadId, messageId, panel, archived);
	if (viewModel.thread) {
		return (
			<div className="flex h-full min-h-0">
				{space.kind === "channel" && <NewThreadDialogView channel={space.channel} />}
				<ThreadActionsView
					threadId={viewModel.thread.id}
					closePath={viewModel.thread.closePath}
					panelPath={viewModel.thread.panelPath}
					panelWide={viewModel.thread.panelWide}
					listScope={viewModel.thread.listScope}
					moves={viewModel.thread.moves}
					state={viewModel.thread.state}
					notify={viewModel.thread.notify.mode}
					inChannel={space.kind === "channel"}
				/>
				{!viewModel.thread.listHidden && (
					<ThreadListView
						onHide={handlers.onToggleThreadList}
						title={viewModel.title}
						link={viewModel.link}
						items={viewModel.thread.list}
						older={viewModel.older}
						onLoadOlder={handlers.onLoadOlder}
					/>
				)}
				<ThreadView
					thread={viewModel.thread}
					link={viewModel.link}
					target={viewModel.target}
					spaceId={viewModel.spaceId}
					approval={handlers}
					onRetry={handlers.onRetryThread}
					onTryAgain={handlers.onTryAgain}
					onRetrySend={handlers.onRetrySend}
					onStartConversation={handlers.onStartConversation}
					onDiscard={handlers.onDiscard}
					onToggleList={handlers.onToggleThreadList}
					onTogglePanel={handlers.onToggleThreadPanel}
					onClose={handlers.onCloseThread}
					onReopen={handlers.onReopenThread}
					reactions={handlers}
					onToggleMute={handlers.onToggleThreadMute}
					onToggleFollow={handlers.onToggleThreadFollow}
				/>
				<ThreadSidePanelView
					threadId={viewModel.thread.id}
					myUserId={viewModel.thread.myUserId}
					threadPath={viewModel.thread.threadPath}
					myMessageIds={viewModel.thread.myMessageIds}
					open={viewModel.thread.panelOpen}
					hiddenWide={viewModel.thread.panelHidden || parsePanel(panel)?.kind === "diff"}
					closeHref={viewModel.thread.panelPath}
					narrow={viewModel.thread.narrow}
					onDismiss={handlers.onOpenPath}
					onHide={handlers.onToggleThreadPanel}
				/>
				<DiffPanelView
					threadId={viewModel.thread.id}
					threadPath={viewModel.thread.threadPath}
					panel={panel}
					search={diff}
				/>
			</div>
		);
	}
	return (
		<section aria-label={viewModel.title} className="flex h-full min-h-0 min-w-0 flex-col gap-3">
			<ThreadCloseConfirmationView threadId={null} />
			{space.kind === "channel" && <NewThreadDialogView channel={space.channel} />}
			<header className="flex flex-col gap-0.5">
				<div className="flex min-w-0 items-center gap-2">
					<h1 className="shrink-0 font-semibold text-2xl">{viewModel.title}</h1>
					{viewModel.channelId && (
						<ChannelRepoTagView
							channelId={viewModel.channelId}
							repo={viewModel.channelRepo}
							removed={viewModel.channelRepoRemoved}
							canSet={viewModel.canSetChannelRepo}
						/>
					)}
					{space.kind !== "self" && viewModel.spaceId && (
						<SpaceStarView spaceId={viewModel.spaceId} label={viewModel.title} kind={space.kind} />
					)}
					<div className="ml-auto flex shrink-0 items-center gap-2">
						{space.kind === "channel" && (
							<span className="max-md:hidden">
								<NewThreadHeaderButtonView channel={space.channel} />
							</span>
						)}
						{viewModel.agents.map((agent) => (
							<span key={agent.id} className="max-sm:hidden">
								<AgentPresenceView agentId={agent.id} name={agent.name} />
							</span>
						))}
						{viewModel.agents.length > 0 && (
							<Badge className="sm:hidden" data-testid="agents-count">
								{viewModel.agentsCount}
							</Badge>
						)}
						{viewModel.channelNotify && (
							<NotifyMenuView
								notify={viewModel.channelNotify}
								onToggleMute={handlers.onToggleChannelMute}
								onToggleFollow={handlers.onToggleChannelFollow}
							/>
						)}
						{viewModel.channelId && (
							<ChannelMenuView
								label={viewModel.channelMenuLabel}
								onChooseRepo={handlers.onChooseChannelRepo}
							/>
						)}
					</div>
				</div>
				{viewModel.subtitle && <p className="text-ink-muted text-sm">{viewModel.subtitle}</p>}
				{space.kind === "channel" && (
					<div className="pt-2 md:hidden [&>*]:w-full">
						<NewThreadHeaderButtonView channel={space.channel} narrow />
					</div>
				)}
				{space.kind === "channel" && (
					<div className="flex items-center gap-4">
						<ChannelActionsView
							channel={space.channel}
							archived={viewModel.archived}
							channelId={viewModel.channelId}
							channelNotify={viewModel.channelNotifyMode}
							channelRepo={viewModel.channelRepo}
						/>
						<CommandLink
							href={
								viewModel.archived
									? paths.channel(space.channel)
									: paths.channelArchived(space.channel)
							}
							title={translate("chat.archived.hint")}
							className="text-accent-strong text-sm hover:underline"
						>
							{viewModel.archived
								? translate("chat.archived.hide")
								: translate("chat.archived.show")}
						</CommandLink>
					</div>
				)}
				{viewModel.archived && (
					<p className="font-medium text-ink-muted text-sm">{translate("chat.archived.title")}</p>
				)}
			</header>
			{viewModel.status === "failed" && (
				<div className="flex items-center gap-3">
					<p className="text-danger">{translate("chat.failed")}</p>
					<Button onClick={handlers.onRetryLoad}>{translate("common.retry")}</Button>
				</div>
			)}
			{/* column-reverse keeps the newest message in view as new ones arrive */}
			<ScrollArea className="flex-1" viewportClassName="flex flex-col-reverse">
				<div className="flex flex-col gap-3">
					{viewModel.status === "loading" && viewModel.isEmpty && (
						<p className="text-ink-muted">{translate("chat.loading")}</p>
					)}
					{viewModel.status === "ready" &&
						viewModel.isEmpty &&
						viewModel.pending.length === 0 &&
						(viewModel.archived ? (
							<p className="text-ink-muted">{translate("chat.archived.empty")}</p>
						) : space.kind === "self" ? (
							<SelfChatEmptyView />
						) : space.kind === "channel" ? (
							<p className="text-ink-muted">{translate("chat.empty.channel")}</p>
						) : (
							<p className="text-ink-muted">{translate("chat.empty")}</p>
						))}
					{viewModel.older !== "none" && (
						<Button
							variant="ghost"
							className="self-center text-sm"
							disabled={viewModel.older === "loading"}
							onClick={handlers.onLoadOlder}
						>
							{viewModel.older === "loading"
								? translate("chat.loadingOlder")
								: translate("chat.loadOlder")}
						</Button>
					)}
					<ol aria-label={translate("chat.messages")} className="flex flex-col">
						{viewModel.timeline.map((item) => (
							<Selectable
								key={item.id}
								selected={item.id === viewModel.selectedId}
								onSelect={() => handlers.onSelect(item.id)}
								onOpen={() => handlers.onOpenPath(item.path)}
								openHref={item.path}
								openLabel={translate("chat.openThread")}
								className="border-line border-t py-3 first:border-t-0 first:pt-0 hover:bg-hover data-[selected=true]:bg-selected"
							>
								<MessageView message={item.message} approval={handlers} />
								<footer className="mt-2 flex items-baseline gap-2 pl-[calc(2px+0.75rem)] text-xs">
									<SpaceLinkView
										link={viewModel.link}
										threadId={item.id}
										className="font-medium text-accent-strong hover:underline"
									>
										{item.replies}
									</SpaceLinkView>
									{item.lastReply && <span className="text-ink-muted">{item.lastReply}</span>}
									{item.stateLabel && <Badge>{item.stateLabel}</Badge>}
								</footer>
							</Selectable>
						))}
						{viewModel.pending.map((message) => (
							<li key={message.clientId} className="border-line border-t py-3">
								<PendingMessageView
									message={message}
									onRetry={handlers.onRetrySend}
									onDiscard={handlers.onDiscard}
								/>
							</li>
						))}
					</ol>
				</div>
			</ScrollArea>
			{space.kind !== "channel" && (
				<ComposerView
					target={viewModel.target}
					spaceId={viewModel.spaceId}
					threadId={null}
					label={viewModel.composerLabel}
					where={viewModel.title}
					startConversation={handlers.onStartConversation}
				/>
			)}
		</section>
	);
}
