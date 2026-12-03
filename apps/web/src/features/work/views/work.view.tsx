import { Link } from "@tanstack/react-router";
import { translate } from "@/core/i18n/translate";
import { Badge } from "@/shared/ui/badge";
import { Button } from "@/shared/ui/button";
import type { WorkItemViewModel } from "../types/work.types";
import { useWorkStatus } from "../use-cases/use-work-status.use-case";

function OpenLink({ item }: { item: WorkItemViewModel }) {
	return item.link.kind === "channel" ? (
		<Link
			to="/channels/$channel/threads/$threadId"
			params={{ channel: item.link.channel, threadId: item.link.threadId }}
			className="font-medium text-accent-strong hover:underline"
		>
			{item.openLabel}
		</Link>
	) : (
		<Link
			to="/direct/$conversationId/threads/$threadId"
			params={{ conversationId: item.link.conversationId, threadId: item.link.threadId }}
			className="font-medium text-accent-strong hover:underline"
		>
			{item.openLabel}
		</Link>
	);
}

/** Work in progress at a glance: the home page once you're signed in (#176). */
export function WorkView() {
	const { viewModel, handlers } = useWorkStatus();
	return (
		<div className="flex max-w-4xl flex-col gap-6">
			<header className="flex flex-col gap-1">
				<h1 className="font-semibold text-2xl">{translate("work.title")}</h1>
				<p className="text-ink-muted text-sm">{translate("work.description")}</p>
			</header>
			{viewModel.status === "loading" && (
				<p className="text-ink-muted">{translate("work.loading")}</p>
			)}
			{viewModel.status === "failed" && (
				<div className="flex items-center gap-3">
					<p className="text-danger">{translate("work.failed")}</p>
					<Button onClick={handlers.onRetry}>{translate("common.retry")}</Button>
				</div>
			)}
			{viewModel.sections.map((section) => (
				<section key={section.section} aria-label={section.title} className="flex flex-col gap-2">
					<h2 className="font-semibold text-lg">{section.title}</h2>
					{section.items.length === 0 && <p className="text-ink-muted text-sm">{section.empty}</p>}
					<ul className="flex flex-col gap-2">
						{section.items.map((item) => (
							<li
								key={item.id}
								className="flex flex-col gap-1 rounded-panel border border-line bg-surface p-3"
							>
								<div className="flex flex-wrap items-center gap-2">
									<span className="font-medium">{item.title}</span>
									<Badge tone={item.tone}>{item.stateLabel}</Badge>
									<span className="text-ink-muted text-sm">{item.elapsed}</span>
								</div>
								{item.who && <p className="text-ink-muted text-sm">{item.who}</p>}
								{item.details.length > 0 && (
									<p className="text-ink-muted text-sm">{item.details.join(" · ")}</p>
								)}
								{item.statusText && (
									<p className="text-sm">
										<span className="text-ink-muted">{translate("work.status")} </span>
										{item.statusText}
									</p>
								)}
								<div className="flex items-center gap-3 text-sm">
									<OpenLink item={item} />
									{item.stopSessionId && (
										<Button
											onClick={() => item.stopSessionId && handlers.onStop(item.stopSessionId)}
										>
											{translate("work.stop")}
										</Button>
									)}
								</div>
							</li>
						))}
					</ul>
				</section>
			))}
		</div>
	);
}
