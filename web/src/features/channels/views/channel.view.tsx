import { Link } from "@tanstack/react-router";
import { translate } from "@/core/i18n/translate";
import { Button } from "@/shared/ui/button";
import { Card } from "@/shared/ui/card";
import { useChannel } from "../use-cases/use-channel.use-case";
import { MessageView } from "./message.view";

/** A channel's threads, latest activity first. */
export function ChannelView({ channel }: { channel: string }) {
	const { viewModel, handlers } = useChannel(channel);
	return (
		<div className="flex max-w-3xl flex-col gap-4">
			<header className="flex flex-col gap-1">
				<h1 className="font-semibold text-2xl">{viewModel.title}</h1>
				{viewModel.topic && <p className="text-ink-muted">{viewModel.topic}</p>}
			</header>
			{viewModel.status === "loading" && viewModel.isEmpty && (
				<p className="text-ink-muted">{translate("threads.loading")}</p>
			)}
			{viewModel.status === "failed" && (
				<div className="flex items-center gap-3">
					<p className="text-danger">{translate("threads.failed")}</p>
					<Button onClick={handlers.onRetry}>{translate("common.retry")}</Button>
				</div>
			)}
			{viewModel.status === "ready" && viewModel.isEmpty && (
				<p className="text-ink-muted">{translate("threads.empty")}</p>
			)}
			{!viewModel.isEmpty && (
				<ul aria-label={translate("threads.title")} className="flex flex-col gap-2">
					{viewModel.items.map((item) => (
						<li key={item.id}>
							<Link
								to="/channels/$channel/threads/$threadId"
								params={{ channel: viewModel.name, threadId: item.id }}
								className="block"
							>
								<Card className="flex flex-col gap-2 hover:bg-surface-sunken">
									<MessageView message={item.root} />
									<footer className="flex gap-2 text-ink-muted text-xs">
										<span>{item.replies}</span>
										<span>{item.lastActivity}</span>
									</footer>
								</Card>
							</Link>
						</li>
					))}
				</ul>
			)}
		</div>
	);
}
