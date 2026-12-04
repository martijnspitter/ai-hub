import { translate } from "@/core/i18n/translate";
import { paths } from "@/shared/lib/paths";
import { Badge } from "@/shared/ui/badge";
import { Button } from "@/shared/ui/button";
import { CommandLink } from "@/shared/ui/command-link";
import { Selectable } from "@/shared/ui/selectable";
import { useChannelTasks } from "../use-cases/use-channel-tasks.use-case";

/** A channel's tasks: granular work agents claim with a lease (ADR-0010), each linking to its thread. */
export function TaskListView({ channel }: { channel: string }) {
	const { viewModel, handlers } = useChannelTasks(channel);
	return (
		<div className="flex max-w-4xl flex-col gap-4">
			<header className="flex flex-col gap-1">
				<h1 className="font-semibold text-2xl">{translate("tasks.title", { channel })}</h1>
				<p className="text-ink-muted text-sm">{translate("tasks.description")}</p>
				<Button asChild className="self-start">
					<CommandLink href={paths.channel(channel)}>
						{translate("tasks.back", { channel })}
					</CommandLink>
				</Button>
			</header>
			{viewModel.status === "loading" && viewModel.tasks.length === 0 && (
				<p className="text-ink-muted">{translate("tasks.loading")}</p>
			)}
			{viewModel.status === "failed" && (
				<div className="flex items-center gap-3">
					<p className="text-danger">{translate("tasks.failed")}</p>
					<Button onClick={handlers.onRetry}>{translate("common.retry")}</Button>
				</div>
			)}
			{viewModel.status === "ready" && viewModel.tasks.length === 0 && (
				<p className="text-ink-muted">{translate("tasks.empty")}</p>
			)}
			<ul aria-label={translate("tasks.list")} className="flex flex-col gap-2">
				{viewModel.tasks.map((task) => (
					<Selectable
						key={task.id}
						selected={task.id === viewModel.selectedId}
						onSelect={() => handlers.onSelect(task.id)}
						className="flex flex-col gap-1 rounded-panel border border-line bg-surface p-3 data-[selected=true]:bg-selected"
					>
						<div className="flex items-center gap-2">
							<CommandLink
								href={paths.channelThread(task.channel, task.threadId)}
								className="font-medium hover:underline"
							>
								{task.title}
							</CommandLink>
							<Badge tone={task.tone}>{task.status}</Badge>
						</div>
						<div className="flex flex-wrap items-center gap-2 text-ink-muted text-sm">
							{task.dependencies && <span>{task.dependencies}</span>}
							{task.assignee && <span>{task.assignee}</span>}
							{task.result && <span>{task.result}</span>}
						</div>
					</Selectable>
				))}
			</ul>
		</div>
	);
}
