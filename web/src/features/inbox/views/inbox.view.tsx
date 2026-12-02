import { Link } from "@tanstack/react-router";
import { markdownLabels } from "@/core/i18n/markdown-labels";
import { translate } from "@/core/i18n/translate";
import { Button } from "@/shared/ui/button";
import { Card } from "@/shared/ui/card";
import { Markdown } from "@/shared/ui/markdown";
import { type InboxItemTarget, useInbox } from "../use-cases/use-inbox.use-case";

/** What needs you: mentions, direct messages and replies, newest first. */
export function InboxView() {
	const { viewModel, handlers } = useInbox();
	return (
		<div className="flex max-w-3xl flex-col gap-4">
			<h1 className="font-semibold text-2xl">{translate("inbox.title")}</h1>
			{!viewModel.loaded && <p className="text-ink-muted">{translate("inbox.loading")}</p>}
			{viewModel.isEmpty && <p className="text-ink-muted">{translate("inbox.empty")}</p>}
			{viewModel.items.length > 0 && (
				<ul aria-label={translate("inbox.title")} className="flex flex-col gap-2">
					{viewModel.items.map((item) => (
						<li key={item.id}>
							<Card className="flex flex-col gap-2">
								<header className="flex flex-wrap items-baseline gap-x-2 text-sm">
									<span className="font-medium">{item.why}</span>
									<span>{item.author}</span>
									<span className="text-ink-muted">{item.where}</span>
									<time className="text-ink-muted text-xs">{item.time}</time>
								</header>
								<Markdown body={item.body} labels={markdownLabels()} />
								<footer className="flex gap-2">
									<Button asChild variant="primary">
										<TargetLink target={item.target} />
									</Button>
									<Button onClick={() => handlers.onDone(item.id)}>
										{translate("inbox.done")}
									</Button>
								</footer>
							</Card>
						</li>
					))}
				</ul>
			)}
		</div>
	);
}

function TargetLink({ target, ...props }: { target: InboxItemTarget }) {
	return target.kind === "channel" ? (
		<Link
			{...props}
			to="/channels/$channel/threads/$threadId"
			params={{ channel: target.channel, threadId: target.threadId }}
		>
			{translate("inbox.open")}
		</Link>
	) : (
		<Link
			{...props}
			to="/direct/$conversationId/threads/$threadId"
			params={{ conversationId: target.conversationId, threadId: target.threadId }}
		>
			{translate("inbox.open")}
		</Link>
	);
}
