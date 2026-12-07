import { translate } from "@/core/i18n/translate";
import { GetStartedCardView } from "@/features/onboarding";
import { UsageLineView, UsageSummaryView } from "@/features/usage";
import { paths } from "@/shared/lib/paths";
import { Badge } from "@/shared/ui/badge";
import { Button } from "@/shared/ui/button";
import { CommandLink } from "@/shared/ui/command-link";
import { Selectable } from "@/shared/ui/selectable";
import type { WorkItemViewModel } from "../types/work.types";
import { useWorkStatus } from "../use-cases/use-work-status.use-case";

const rowClass = "rounded-control px-2 py-1 data-[selected=true]:bg-selected";
const cardClass =
	"rounded-panel border border-line bg-surface p-3 data-[selected=true]:bg-selected";

function OpenLink({ item }: { item: WorkItemViewModel }) {
	return (
		<CommandLink
			href={
				item.link.kind === "channel"
					? paths.channelThread(item.link.channel, item.link.threadId)
					: paths.conversationThread(item.link.conversationId, item.link.threadId)
			}
			className="font-medium text-accent-strong hover:underline"
		>
			{item.openLabel}
		</CommandLink>
	);
}

/** What a work item shows, in a selectable row and in the folded idle sessions alike. */
function ItemBody({
	item,
	onStop,
	onCopyTail,
}: {
	item: WorkItemViewModel;
	onStop: (sessionId: string) => void;
	onCopyTail: (sessionId: string, runnerName: string) => void;
}) {
	return (
		<>
			<div className="flex flex-wrap items-center gap-2">
				<span className="font-medium">{item.title}</span>
				<Badge tone={item.tone}>{item.stateLabel}</Badge>
				<span className="text-ink-muted text-sm">{item.elapsed}</span>
			</div>
			{item.who && <p className="text-ink-muted text-sm">{item.who}</p>}
			{item.details.length > 0 && (
				<p className="text-ink-muted text-sm">{item.details.join(" · ")}</p>
			)}
			{item.resumeNote && <p className="text-ink-muted text-sm">{item.resumeNote}</p>}
			{item.endNote && <p className="text-ink-muted text-sm">{item.endNote}</p>}
			{item.statusText && (
				<p className="text-sm">
					<span className="text-ink-muted">{translate("work.status")} </span>
					{item.statusText}
				</p>
			)}
			{item.usageSessionId && <UsageLineView kind="session" id={item.usageSessionId} />}
			{item.note && (
				<p className="whitespace-pre-line text-sm" data-testid="session-note">
					{item.note}
				</p>
			)}
			<div className="flex items-center gap-3 text-sm">
				<OpenLink item={item} />
				{item.stopSessionId && (
					<Button onClick={() => item.stopSessionId && onStop(item.stopSessionId)}>
						{translate("work.stop")}
					</Button>
				)}
				{item.copyTail && (
					<Button
						onClick={() =>
							item.copyTail && onCopyTail(item.copyTail.sessionId, item.copyTail.runnerName)
						}
					>
						{translate("session.tail.copy")}
					</Button>
				)}
			</div>
		</>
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
			<GetStartedCardView />
			{viewModel.status === "loading" && (
				<p className="text-ink-muted">{translate("work.loading")}</p>
			)}
			{viewModel.status === "failed" && (
				<div className="flex items-center gap-3">
					<p className="text-danger">{translate("work.failed")}</p>
					<Button onClick={handlers.onRetry}>{translate("common.retry")}</Button>
				</div>
			)}
			<UsageSummaryView />
			<section aria-label={translate("work.swarms.title")} className="flex flex-col gap-2">
				<h2 className="font-semibold text-lg">{translate("work.swarms.title")}</h2>
				{viewModel.status === "ready" && viewModel.swarms.length === 0 && (
					<p className="text-ink-muted text-sm">{translate("work.swarms.empty")}</p>
				)}
				<ul className="flex flex-col gap-2">
					{viewModel.swarms.map((swarm) => (
						<li
							key={swarm.id}
							className="flex flex-col gap-2 rounded-panel border border-line bg-surface p-3"
						>
							<div className="flex flex-wrap items-center gap-2">
								<span className="font-medium">{swarm.title}</span>
								<span className="text-ink-muted text-sm">{swarm.summary}</span>
								<span className="text-ink-muted text-sm">{swarm.elapsed}</span>
							</div>
							<ul className="flex flex-col gap-1">
								{swarm.subAgents.map((sub) => (
									<Selectable
										key={sub.key}
										selected={sub.key === viewModel.selectedId}
										onSelect={() => handlers.onSelect(sub.key)}
										className={`${rowClass} flex flex-wrap items-center gap-2 text-sm`}
									>
										<span className="font-medium">{sub.label}</span>
										<Badge tone={sub.tone}>{sub.stateLabel}</Badge>
										<span className="text-ink-muted">{sub.brief}</span>
										{sub.stop && (
											<Button
												onClick={() =>
													sub.stop && handlers.onStopSubAgent(sub.stop.swarmId, sub.stop.number)
												}
											>
												{translate("work.subAgent.stop")}
											</Button>
										)}
									</Selectable>
								))}
							</ul>
							<UsageLineView kind="swarm" id={swarm.id} />
							<CommandLink
								href={paths.swarm(swarm.id)}
								className="font-medium text-accent-strong text-sm hover:underline"
							>
								{translate("work.swarm.watch")}
							</CommandLink>
						</li>
					))}
				</ul>
			</section>
			{viewModel.sections.map((section) => (
				<section key={section.section} aria-label={section.title} className="flex flex-col gap-2">
					<h2 className="font-semibold text-lg">{section.title}</h2>
					{section.items.length === 0 && <p className="text-ink-muted text-sm">{section.empty}</p>}
					<ul className="flex flex-col gap-2">
						{section.items.map((item) => (
							<Selectable
								key={item.id}
								selected={item.id === viewModel.selectedId}
								onSelect={() => handlers.onSelect(item.id)}
								className={`${cardClass} flex flex-col gap-1`}
							>
								<ItemBody item={item} onStop={handlers.onStop} onCopyTail={handlers.onCopyTail} />
							</Selectable>
						))}
					</ul>
					{section.idleItems.length > 0 && (
						<details className="group flex flex-col gap-2" data-testid="idle-sessions">
							<summary className="w-fit cursor-pointer text-ink-muted text-sm hover:text-ink">
								{section.idleTitle}
							</summary>
							<ul className="mt-2 flex flex-col gap-2">
								{section.idleItems.map((item) => (
									<li key={item.id} className={`${cardClass} flex flex-col gap-1`}>
										<ItemBody
											item={item}
											onStop={handlers.onStop}
											onCopyTail={handlers.onCopyTail}
										/>
									</li>
								))}
							</ul>
						</details>
					)}
				</section>
			))}
			<section aria-label={translate("work.tasks.title")} className="flex flex-col gap-2">
				<h2 className="font-semibold text-lg">{translate("work.tasks.title")}</h2>
				{viewModel.status === "ready" && viewModel.tasks.length === 0 && (
					<p className="text-ink-muted text-sm">{translate("work.tasks.empty")}</p>
				)}
				<ul className="flex flex-col gap-2">
					{viewModel.tasks.map((task) => (
						<Selectable
							key={task.id}
							selected={task.id === viewModel.selectedId}
							onSelect={() => handlers.onSelect(task.id)}
							className={`${cardClass} flex flex-wrap items-center gap-2`}
						>
							<span className="font-medium">{task.title}</span>
							<span className="text-ink-muted text-sm">{task.elapsed}</span>
							<CommandLink
								href={paths.channelThread(task.channel, task.threadId)}
								className="font-medium text-accent-strong text-sm hover:underline"
							>
								{translate("work.open")}
							</CommandLink>
						</Selectable>
					))}
				</ul>
			</section>
		</div>
	);
}
