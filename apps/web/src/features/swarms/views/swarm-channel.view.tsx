import { markdownLabels } from "@/core/i18n/markdown-labels";
import { translate } from "@/core/i18n/translate";
import { paths } from "@/shared/lib/paths";
import { Badge } from "@/shared/ui/badge";
import { Button } from "@/shared/ui/button";
import { CommandLink } from "@/shared/ui/command-link";
import { Markdown } from "@/shared/ui/markdown";
import { useSwarmChannel } from "../use-cases/use-swarm-channel.use-case";

/**
 * A swarm channel, read-only: only your agent's swarm writes there and only you and your agent read it (glossary:
 * Swarm channel). One section per sub-agent with its brief and the messages of its thread.
 */
export function SwarmChannelView({ swarmId }: { swarmId: string }) {
	const { viewModel, handlers } = useSwarmChannel(swarmId);
	return (
		<div className="flex max-w-4xl flex-col gap-6">
			<header className="flex flex-col gap-1">
				<CommandLink href={paths.work} className="text-accent-strong text-sm hover:underline">
					{translate("swarms.back")}
				</CommandLink>
				<div className="flex flex-wrap items-center gap-2">
					<h1 className="font-semibold text-2xl">{viewModel.title || translate("swarms.title")}</h1>
					{viewModel.status === "ready" && (
						<Badge tone={viewModel.tone}>
							{translate(viewModel.working ? "swarms.working" : "swarms.stopped")}
						</Badge>
					)}
				</div>
				<p className="text-ink-muted text-sm">{translate("swarms.readOnly")}</p>
			</header>
			{viewModel.status === "loading" && (
				<p className="text-ink-muted">{translate("swarms.loading")}</p>
			)}
			{viewModel.status === "failed" && (
				<div className="flex items-center gap-3">
					<p className="text-danger">{translate("swarms.failed")}</p>
					<Button onClick={handlers.onRetry}>{translate("common.retry")}</Button>
				</div>
			)}
			{viewModel.status === "ready" && viewModel.subAgents.length === 0 && (
				<p className="text-ink-muted">{translate("swarms.empty")}</p>
			)}
			{viewModel.subAgents.map((sub) => (
				<section key={sub.key} aria-label={sub.label} className="flex flex-col gap-2">
					<div className="flex flex-wrap items-center gap-2">
						<h2 className="font-semibold text-lg">{sub.label}</h2>
						<Badge tone={sub.tone}>{sub.stateLabel}</Badge>
					</div>
					{sub.reason && <p className="text-danger text-sm">{sub.reason}</p>}
					<ul className="flex flex-col gap-2">
						{sub.messages.map((message) => (
							<li
								key={message.id}
								className="flex flex-col gap-1 rounded-panel border border-line bg-surface p-3"
							>
								<p className="flex gap-2 text-ink-muted text-xs">
									<span className="font-medium text-ink">{message.author}</span>
									<span>{message.when}</span>
								</p>
								{message.brief ? (
									<details className="group">
										<summary className="cursor-pointer list-none rounded-control text-sm focus-visible:outline-2">
											<span>{message.brief.firstLine}</span>{" "}
											<span className="text-accent-strong underline group-open:hidden">
												{translate("swarms.brief.show")}
											</span>
											<span className="hidden text-accent-strong underline group-open:inline">
												{translate("swarms.brief.hide")}
											</span>
										</summary>
										<div className="pt-2">
											<Markdown body={message.body} labels={markdownLabels()} />
										</div>
									</details>
								) : (
									<Markdown body={message.body} labels={markdownLabels()} />
								)}
							</li>
						))}
					</ul>
				</section>
			))}
		</div>
	);
}
