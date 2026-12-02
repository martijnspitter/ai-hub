import { translate } from "@/core/i18n/translate";
import { AgentPresenceView } from "@/features/agent";
import { Button } from "@/shared/ui/button";
import type { ChatSpace } from "../types/chat.types";
import { useChat } from "../use-cases/use-chat.use-case";
import { ComposerView } from "./composer.view";
import { MessageView } from "./message.view";
import { PendingMessageView } from "./pending-message.view";
import { SpaceLinkView } from "./space-link.view";

/**
 * A channel or direct conversation as a chat: top-level messages oldest first, newest right above the composer; each
 * starts a thread that opens beside the chat with its own composer.
 */
export function ChatView({ space, threadId }: { space: ChatSpace; threadId: string | null }) {
	const { viewModel, handlers } = useChat(space, threadId);
	return (
		<div className="flex h-full min-h-0 gap-4">
			<section aria-label={viewModel.title} className="flex min-w-0 flex-1 flex-col gap-3">
				<header className="flex flex-col gap-0.5">
					<div className="flex items-center gap-2">
						<h1 className="font-semibold text-2xl">{viewModel.title}</h1>
						{viewModel.agents.map((agent) => (
							<AgentPresenceView key={agent.id} agentId={agent.id} name={agent.name} />
						))}
					</div>
					{viewModel.subtitle && <p className="text-ink-muted text-sm">{viewModel.subtitle}</p>}
				</header>
				{viewModel.status === "failed" && (
					<div className="flex items-center gap-3">
						<p className="text-danger">{translate("chat.failed")}</p>
						<Button onClick={handlers.onRetryLoad}>{translate("common.retry")}</Button>
					</div>
				)}
				{/* column-reverse keeps the newest message in view as new ones arrive */}
				<div className="flex min-h-0 flex-1 flex-col-reverse overflow-y-auto">
					<div className="flex flex-col gap-3">
						{viewModel.status === "loading" && viewModel.isEmpty && (
							<p className="text-ink-muted">{translate("chat.loading")}</p>
						)}
						{viewModel.status === "ready" &&
							viewModel.isEmpty &&
							viewModel.pending.length === 0 && (
								<p className="text-ink-muted">{translate("chat.empty")}</p>
							)}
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
						<ol aria-label={translate("chat.messages")} className="flex flex-col gap-3">
							{viewModel.timeline.map((item) => (
								<li
									key={item.id}
									className={
										item.isOpen
											? "rounded-panel border border-accent bg-surface p-3"
											: "rounded-panel border border-line bg-surface p-3"
									}
								>
									<MessageView message={item.message} approval={handlers} />
									<footer className="mt-2 flex items-baseline gap-2 text-xs">
										<SpaceLinkView
											link={viewModel.link}
											threadId={item.id}
											className="font-medium text-accent-strong hover:underline"
										>
											{item.replies}
										</SpaceLinkView>
										{item.lastReply && <span className="text-ink-muted">{item.lastReply}</span>}
									</footer>
								</li>
							))}
							{viewModel.pending.map((message) => (
								<li
									key={message.clientId}
									className="rounded-panel border border-line bg-surface p-3"
								>
									<PendingMessageView
										message={message}
										onRetry={handlers.onRetrySend}
										onDiscard={handlers.onDiscard}
									/>
								</li>
							))}
						</ol>
					</div>
				</div>
				<ComposerView
					target={viewModel.target}
					spaceId={viewModel.spaceId}
					threadId={null}
					label={viewModel.composerLabel}
				/>
			</section>
			{viewModel.thread && (
				<aside
					aria-label={translate("thread.title.panel")}
					className="flex w-[28rem] min-w-0 shrink-0 flex-col gap-3 border-line border-l pl-4"
				>
					<header className="flex items-center justify-between">
						<h2 className="font-semibold text-lg">{translate("thread.title.panel")}</h2>
						<SpaceLinkView
							link={viewModel.link}
							className="text-ink-muted text-sm hover:underline"
							aria-label={translate("thread.close")}
						>
							{translate("thread.close")}
						</SpaceLinkView>
					</header>
					{viewModel.thread.status === "failed" && (
						<div className="flex items-center gap-3">
							<p className="text-danger">{translate("thread.failed")}</p>
							<Button onClick={handlers.onRetryThread}>{translate("common.retry")}</Button>
						</div>
					)}
					<div className="flex min-h-0 flex-1 flex-col-reverse overflow-y-auto">
						<ol aria-label={translate("thread.messages")} className="flex flex-col gap-3">
							{viewModel.thread.status === "loading" && viewModel.thread.messages.length === 0 && (
								<li className="text-ink-muted">{translate("thread.loading")}</li>
							)}
							{viewModel.thread.messages.map((message) => (
								<li key={message.id}>
									<MessageView message={message} approval={handlers} />
								</li>
							))}
							{viewModel.thread.pending.map((message) => (
								<li key={message.clientId}>
									<PendingMessageView
										message={message}
										onRetry={handlers.onRetrySend}
										onDiscard={handlers.onDiscard}
									/>
								</li>
							))}
						</ol>
					</div>
					<ComposerView
						target={viewModel.target}
						spaceId={viewModel.spaceId}
						threadId={viewModel.thread.id}
						label={translate("thread.composer.label")}
					/>
				</aside>
			)}
		</div>
	);
}
