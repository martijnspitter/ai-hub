import { DiffPanelView } from "@/features/diffs";
import { NewThreadDialogView } from "@/features/new-thread";
import type { ChatSpace } from "@/features/spaces";
import { ThreadSidePanelView } from "@/features/thread-overview";
import { type DiffSearch, parsePanel } from "@/shared/lib/panel";
import { useOpenThread } from "../use-cases/use-open-thread.use-case";
import { ThreadView } from "./thread.view";
import { ThreadActionsView } from "./thread-actions.view";
import { ThreadListView } from "./thread-list.view";

/**
 * A channel or direct conversation with a thread open (#159): a compact thread list (`[` hides it) and the thread
 * filling the rest (`Esc` closes it); below `lg` the thread takes the whole screen.
 */
export function OpenThreadView({
	space,
	threadId,
	messageId,
	panel,
	diff,
}: {
	space: ChatSpace;
	threadId: string;
	/** The message to open the thread at (`?message=`). */
	messageId?: string | undefined;
	/** The side panel the URL shows (`?panel=`). */
	panel?: string | undefined;
	diff: DiffSearch;
}) {
	const { viewModel, handlers } = useOpenThread(space, threadId, messageId, panel);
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
