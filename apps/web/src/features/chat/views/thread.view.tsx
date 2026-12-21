import { translate } from "@/core/i18n/translate";
import { ThreadActivityView } from "@/features/activity";
import type { ApprovalHandlers } from "@/features/cards";
import { EventRunView } from "@/features/cards";
import { type ComposerProps, ComposerView } from "@/features/composer";
import { HandoffRequestView } from "@/features/handoffs";
import { NotifyMenuView } from "@/features/notifications";
import { LinkIssueButtonView } from "@/features/references";
import {
	ThreadCloseConfirmationView,
	ThreadLifecycleButtonsView,
} from "@/features/thread-lifecycle";
import { ThreadReferenceStatesView } from "@/features/thread-overview";
import { cx } from "@/shared/lib/cx";
import { Badge } from "@/shared/ui/badge";
import { Button } from "@/shared/ui/button";
import { FollowScroll } from "@/shared/ui/follow-scroll";
import { IconButton } from "@/shared/ui/icon-button";
import type { SpaceLink } from "../types/chat.types";
import type { ReactionHandlers } from "../types/message.types";
import type { OpenThreadViewModel } from "../types/thread.types";
import { MessageView } from "./message.view";
import { PendingMessageView } from "./pending-message.view";
import { SpaceLinkView } from "./space-link.view";

/**
 * The open thread, filling the space it gets (#159): a header with its title and controls, its messages as blocks
 * separated by hairlines, and a full-width composer. One column of its own, so a side panel can join it later.
 */
export function ThreadView({
	thread,
	link,
	target,
	spaceId,
	approval,
	onRetry,
	onTryAgain,
	onRetrySend,
	onStartConversation,
	onDiscard,
	onToggleList,
	onTogglePanel,
	onClose,
	onReopen,
	reactions,
	onToggleMute,
	onToggleFollow,
}: {
	thread: OpenThreadViewModel;
	link: SpaceLink;
	target: ComposerProps["target"];
	spaceId: string | null;
	approval: ApprovalHandlers;
	onRetry: () => void;
	onTryAgain: (agentHandle: string) => void;
	onRetrySend: (clientId: string) => void;
	onStartConversation: ComposerProps["startConversation"];
	onDiscard: (clientId: string) => void;
	onToggleList: () => void;
	onTogglePanel: () => void;
	onClose: () => void;
	onReopen: () => void;
	reactions: ReactionHandlers;
	onToggleMute: () => void;
	onToggleFollow: () => void;
}) {
	return (
		<section
			aria-label={translate("thread.title.panel")}
			className="flex min-h-0 min-w-0 flex-1 flex-col"
		>
			<header className="flex flex-wrap items-center gap-x-2 gap-y-1 border-line border-b px-4 py-2 lg:px-6">
				<SpaceLinkView
					link={link}
					className="shrink-0 rounded-control px-2 py-1 text-accent-strong text-sm hover:bg-hover lg:hidden"
				>
					{thread.backLabel}
				</SpaceLinkView>
				{thread.listHidden && (
					<IconButton
						icon="panelLeftOpen"
						label={translate("thread.list.show")}
						hint={translate("thread.list.show.hint")}
						expanded={false}
						className="max-lg:hidden"
						onClick={onToggleList}
					/>
				)}
				<h2 className="min-w-32 flex-1 truncate font-semibold">{thread.title}</h2>
				{thread.state !== "open" && (
					<Badge tone="neutral" title={thread.stateHint}>
						{thread.stateLabel}
					</Badge>
				)}
				{thread.repo && (
					<span
						data-testid="thread-repo"
						className="shrink-0 text-ink-muted text-sm"
						title={thread.repoHint}
					>
						{thread.repoLabel}
						{thread.repoRemoved && (
							<span data-testid="thread-repo-removed" className="ml-1 italic">
								{translate("repos.removed")}
							</span>
						)}
					</span>
				)}
				<NotifyMenuView
					notify={thread.notify}
					onToggleMute={onToggleMute}
					onToggleFollow={onToggleFollow}
				/>
				<LinkIssueButtonView threadId={thread.id} />
				{target?.kind === "channel" && <HandoffRequestView key={thread.id} threadId={thread.id} />}
				{thread.state !== "open" && (
					<Button
						variant="ghost"
						className="shrink-0"
						title={translate("thread.reopenAction.hint")}
						onClick={onReopen}
					>
						{translate("thread.reopenAction")}
					</Button>
				)}
				<ThreadLifecycleButtonsView threadId={thread.id} state={thread.state} />
				<SpaceLinkView
					link={link}
					className="hidden shrink-0 rounded-control px-3 py-1.5 text-ink-muted text-sm hover:bg-hover hover:text-ink lg:inline-flex"
					aria-label={translate("thread.leave")}
				>
					<span title={translate("thread.leave.hint")}>{translate("thread.leave")}</span>
				</SpaceLinkView>
				{!thread.panelShown && (
					<IconButton
						icon="panelRightOpen"
						label={translate("overview.show")}
						hint={translate("overview.show.hint")}
						expanded={false}
						onClick={onTogglePanel}
					/>
				)}
			</header>
			<ThreadCloseConfirmationView threadId={thread.id} />
			{thread.suggestClose && (
				<div className="flex items-center gap-2 border-line border-b bg-surface-sunken px-4 py-1.5 text-ink-muted text-sm lg:px-6">
					<span>{translate("thread.suggestClose")}</span>
					<Button variant="ghost" className="text-sm" onClick={onClose}>
						{translate("thread.closeAction")}
					</Button>
				</div>
			)}
			{thread.status === "failed" && (
				<div className="flex items-center gap-3 px-4 pt-3 lg:px-6">
					<p className="text-danger">{translate("thread.failed")}</p>
					<Button onClick={onRetry}>{translate("common.retry")}</Button>
				</div>
			)}
			{/* Top-aligned, a thread reads like a document; a long one opens at, and follows, its newest message. */}
			<FollowScroll
				resetKey={thread.id}
				tailKey={thread.pending.at(-1)?.clientId ?? thread.messages.at(-1)?.id ?? ""}
				ownKey={thread.pending.at(-1)?.clientId ?? ""}
				focusId={thread.focusedMessageId}
				newLabel={translate("thread.newMessages")}
				className="px-4 lg:px-6"
			>
				<ol aria-label={translate("thread.messages")} className="flex flex-col py-4">
					{thread.status === "loading" && thread.messages.length === 0 && (
						<li className="text-ink-muted">{translate("thread.loading")}</li>
					)}
					<ThreadReferenceStatesView threadId={thread.id} threadPath={thread.threadPath}>
						{thread.rows.map((row) =>
							row.kind === "events" ? (
								<EventRunView
									key={row.key}
									run={row}
									approval={approval}
									focusedId={thread.focusedMessageId}
								/>
							) : (
								<li
									key={row.message.id}
									data-focus-id={row.message.id}
									data-focused={row.message.id === thread.focusedMessageId}
									onMouseEnter={() => reactions.onFocusMessage(row.message.id)}
									onFocus={() => reactions.onFocusMessage(row.message.id)}
									className={cx(
										"data-[focused=true]:rounded-control data-[focused=true]:bg-selected data-[focused=true]:outline-2 data-[focused=true]:outline-focus data-[focused=true]:outline-offset-4",
										!row.message.continued &&
											"mt-3 border-line border-t pt-3 first:mt-0 first:border-t-0 first:pt-0",
									)}
								>
									<MessageView
										message={row.message}
										approval={approval}
										repo={thread.repo}
										reactions={reactions}
										reacting={row.message.id === thread.reactingMessageId}
									/>
								</li>
							),
						)}
					</ThreadReferenceStatesView>
					{thread.pending.map((message) => (
						<li key={message.clientId} className="mt-3 border-line border-t pt-3">
							<PendingMessageView message={message} onRetry={onRetrySend} onDiscard={onDiscard} />
						</li>
					))}
				</ol>
				<ThreadActivityView
					threadId={thread.id}
					myMessageIds={thread.myMessageIds}
					onTryAgain={onTryAgain}
				/>
			</FollowScroll>
			<div className="border-line border-t px-4 py-3 max-md:pb-[max(0.75rem,env(safe-area-inset-bottom))] lg:px-6">
				<ComposerView
					target={target}
					spaceId={spaceId}
					threadId={thread.id}
					label={translate("thread.composer.label")}
					where={thread.spaceTitle}
					startConversation={onStartConversation}
				/>
			</div>
		</section>
	);
}
