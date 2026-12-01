import { Link } from "@tanstack/react-router";
import { translate } from "@/core/i18n/translate";
import { Button } from "@/shared/ui/button";
import { Card } from "@/shared/ui/card";
import { useThread } from "../use-cases/use-thread.use-case";
import { MessageView } from "./message.view";

/** A thread, oldest message first; new replies appear live. Read-only: replying from the web is #27. */
export function ThreadView({ channel, threadId }: { channel: string; threadId: string }) {
	const { viewModel, handlers } = useThread(channel, threadId);
	return (
		<div className="flex max-w-3xl flex-col gap-4">
			<header className="flex flex-col gap-1">
				<Link
					to="/channels/$channel"
					params={{ channel: viewModel.channelName }}
					className="text-accent-strong text-sm hover:underline"
				>
					{viewModel.channelLabel}
				</Link>
				<h1 className="font-semibold text-2xl">{viewModel.title}</h1>
			</header>
			{viewModel.status === "loading" && viewModel.messages.length === 0 && (
				<p className="text-ink-muted">{translate("thread.loading")}</p>
			)}
			{viewModel.status === "failed" && (
				<div className="flex items-center gap-3">
					<p className="text-danger">{translate("thread.failed")}</p>
					<Button onClick={handlers.onRetry}>{translate("common.retry")}</Button>
				</div>
			)}
			{viewModel.messages.length > 0 && (
				<ol aria-label={translate("thread.messages")} className="flex flex-col gap-2">
					{viewModel.messages.map((message) => (
						<li key={message.id}>
							<Card>
								<MessageView message={message} />
							</Card>
						</li>
					))}
				</ol>
			)}
		</div>
	);
}
