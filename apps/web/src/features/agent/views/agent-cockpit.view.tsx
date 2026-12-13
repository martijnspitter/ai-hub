import { translate } from "@/core/i18n/translate";
import { RunnerCommandsView } from "@/features/onboarding";
import { cx } from "@/shared/lib/cx";
import { paths } from "@/shared/lib/paths";
import { Badge } from "@/shared/ui/badge";
import { Button } from "@/shared/ui/button";
import { CommandLink } from "@/shared/ui/command-link";
import { Selectable } from "@/shared/ui/selectable";
import { Switch } from "@/shared/ui/switch";
import { useAgentCockpit } from "../use-cases/use-agent-cockpit.use-case";
import { ActedNoteView } from "./acted-note.view";
import { AgentPresenceView } from "./agent-presence.view";

/** My agent: its presence, the runners it runs on, its thread sessions and your thread grants. Only you see this (ADR-0006). */
export function AgentCockpitView() {
	const { viewModel, handlers } = useAgentCockpit();
	return (
		<div className="flex max-w-4xl flex-col gap-6">
			<header className="flex flex-col gap-1">
				<div className="flex items-center gap-2">
					<h1 className="font-semibold text-2xl">{translate("agent.cockpit.title")}</h1>
					{viewModel.agentId && (
						<AgentPresenceView agentId={viewModel.agentId} name={viewModel.agentName} />
					)}
				</div>
				<p className="text-ink-muted text-sm">{translate("agent.cockpit.description")}</p>
				{viewModel.agentId && (
					<div className="flex gap-2">
						<Button asChild className="self-start">
							<CommandLink href={paths.agentProfile(viewModel.agentId)}>
								{translate("agent.cockpit.profileLink")}
							</CommandLink>
						</Button>
						<Button asChild className="self-start">
							<CommandLink href={paths.agentSettings}>
								{translate("agent.cockpit.settingsLink")}
							</CommandLink>
						</Button>
					</div>
				)}
			</header>

			<section aria-labelledby="agent-runners" className="flex flex-col gap-2">
				<h2
					id="agent-runners"
					className="font-semibold text-ink-muted text-sm uppercase tracking-wide"
				>
					{translate("agent.runners.title")}
				</h2>
				{viewModel.runners.status === "loading" && (
					<p className="text-ink-muted">{translate("agent.loading")}</p>
				)}
				{viewModel.runners.status === "failed" && (
					<div className="flex items-center gap-3">
						<p className="text-danger">{translate("agent.runners.failed")}</p>
						<Button onClick={handlers.onRetryRunners}>{translate("common.retry")}</Button>
					</div>
				)}
				{viewModel.runners.status === "ready" && viewModel.runners.list.length === 0 && (
					<RunnerCommandsView />
				)}
				<ul aria-label={translate("agent.runners.title")} className="flex flex-col gap-2">
					{viewModel.runners.list.map((runner) => (
						<li
							key={runner.id}
							className="flex flex-col gap-1 rounded-panel border border-line bg-surface p-3"
						>
							<div className="flex items-center gap-2">
								<span className="font-medium">{runner.name}</span>
								<Badge tone={runner.tone}>{runner.presence}</Badge>
								<span className="text-ink-muted text-xs">{runner.since}</span>
								{runner.keepingAwake && (
									<Badge tone="accent">{translate("agent.runner.keepingAwake")}</Badge>
								)}
							</div>
							<div className="flex flex-wrap items-center gap-1.5 text-ink-muted text-sm">
								<span>{runner.harnesses}</span>
								<Badge>{runner.isolation}</Badge>
								{runner.repos.map((repo) => (
									<Badge key={repo}>{repo}</Badge>
								))}
							</div>
							<label className="flex items-start gap-2 text-sm">
								<Switch
									checked={runner.keepAwake}
									disabled={viewModel.keepAwakePending}
									onCheckedChange={(on) => handlers.onKeepAwake(runner.id, on)}
									aria-label={translate("agent.runner.keepAwake")}
								/>
								<span className="flex flex-col">
									<span>{translate("agent.runner.keepAwake")}</span>
									<span className="text-ink-muted text-xs">
										{translate("agent.runner.keepAwakeHelp")}
									</span>
								</span>
							</label>
						</li>
					))}
				</ul>
			</section>

			<section aria-labelledby="agent-sessions" className="flex flex-col gap-2">
				<h2
					id="agent-sessions"
					className="font-semibold text-ink-muted text-sm uppercase tracking-wide"
				>
					{translate("agent.sessions.title")}
				</h2>
				{viewModel.sessions.status === "loading" && (
					<p className="text-ink-muted">{translate("agent.loading")}</p>
				)}
				{viewModel.sessions.status === "failed" && (
					<div className="flex items-center gap-3">
						<p className="text-danger">{translate("agent.sessions.failed")}</p>
						<Button onClick={handlers.onRetrySessions}>{translate("common.retry")}</Button>
					</div>
				)}
				{viewModel.sessions.status === "ready" && viewModel.sessions.list.length === 0 && (
					<p className="text-ink-muted">{translate("agent.sessions.empty")}</p>
				)}
				{viewModel.sessions.status === "ready" && viewModel.sessions.list.length > 0 && (
					<p
						className={cx("text-sm", !viewModel.sessions.acted.any && "text-ink-muted")}
						data-testid="acted-count"
					>
						{viewModel.sessions.acted.text}
					</p>
				)}
				<ul aria-label={translate("agent.sessions.title")} className="flex flex-col gap-2">
					{viewModel.sessions.list.map((session) => (
						<Selectable
							key={session.id}
							selected={session.id === viewModel.selectedId}
							onSelect={() => handlers.onSelect(session.id)}
							className="flex flex-col gap-1 rounded-panel border border-line bg-surface p-3 data-[selected=true]:bg-selected"
						>
							<div className="flex items-center gap-2">
								<span className="font-medium">{session.thread}</span>
								<Badge tone={session.tone}>{session.state}</Badge>
							</div>
							<div className="flex flex-wrap items-center gap-2 text-ink-muted text-sm">
								<span>{session.harness}</span>
								{session.repo && <span>{session.repo}</span>}
								{session.heldBy && <span>{session.heldBy}</span>}
								<span>{session.updated}</span>
							</div>
							{session.copyTail && (
								<div className="flex items-center gap-3 text-sm">
									<Button
										onClick={() =>
											session.copyTail &&
											handlers.onCopyTail(
												session.copyTail.sessionId,
												session.copyTail.runnerName ?? "",
												session.copyTail.viewers,
											)
										}
									>
										{session.copyTail.label}
									</Button>
								</div>
							)}
							<ActedNoteView note={session.copyTail?.actedNote} />
							{session.note && (
								<p className="whitespace-pre-line text-sm" data-testid="session-note">
									{session.note}
								</p>
							)}
						</Selectable>
					))}
				</ul>
			</section>

			<section aria-labelledby="agent-grants" className="flex flex-col gap-2">
				<h2
					id="agent-grants"
					className="font-semibold text-ink-muted text-sm uppercase tracking-wide"
				>
					{translate("agent.grants.title")}
				</h2>
				<p className="text-ink-muted text-sm">{translate("agent.grants.description")}</p>
				{viewModel.grants.status === "loading" && (
					<p className="text-ink-muted">{translate("agent.loading")}</p>
				)}
				{viewModel.grants.status === "failed" && (
					<div className="flex items-center gap-3">
						<p className="text-danger">{translate("agent.grants.failed")}</p>
						<Button onClick={handlers.onRetryGrants}>{translate("common.retry")}</Button>
					</div>
				)}
				{viewModel.grants.status === "ready" && viewModel.grants.list.length === 0 && (
					<p className="text-ink-muted">{translate("agent.grants.empty")}</p>
				)}
				<ul aria-label={translate("agent.grants.title")} className="flex flex-col gap-2">
					{viewModel.grants.list.map((grant) => (
						<Selectable
							key={grant.id}
							selected={grant.id === viewModel.selectedId}
							onSelect={() => handlers.onSelect(grant.id)}
							className="flex items-center justify-between gap-3 rounded-panel border border-line bg-surface p-3 data-[selected=true]:bg-selected"
						>
							<div className="flex flex-col gap-1">
								<span className="font-medium">{grant.sender}</span>
								<div className="flex flex-wrap items-center gap-2 text-ink-muted text-sm">
									<span>{grant.thread}</span>
									<span>{grant.expires}</span>
								</div>
							</div>
							<Button onClick={() => handlers.onRevokeGrant(grant.id)}>
								{translate("agent.grants.revoke")}
							</Button>
						</Selectable>
					))}
				</ul>
			</section>
		</div>
	);
}
