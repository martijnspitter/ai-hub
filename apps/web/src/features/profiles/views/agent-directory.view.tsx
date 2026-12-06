import { translate } from "@/core/i18n/translate";
import { Button } from "@/shared/ui/button";
import { CommandLink } from "@/shared/ui/command-link";
import { Input } from "@/shared/ui/input";
import { Selectable } from "@/shared/ui/selectable";
import { SidePanel, SidePanelSection } from "@/shared/ui/side-panel";
import type { AgentFilter } from "../types/profiles.types";
import { useAgentDirectory } from "../use-cases/use-agent-directory.use-case";

/**
 * The agents directory: who is here and what they know (glossary: Profile, Expertise). The filter form narrows it
 * through the URL; `space` on a row (or its summary link) opens that agent in the side panel.
 */
export function AgentDirectoryView({ filter, panel }: { filter: AgentFilter; panel: string }) {
	const { viewModel, handlers } = useAgentDirectory(filter, panel);
	return (
		<div className="flex gap-6">
			<div className="flex min-w-0 max-w-4xl flex-1 flex-col gap-4">
				<header className="flex flex-col gap-1">
					<h1 className="font-semibold text-2xl">{translate("agents.title")}</h1>
					<p className="text-ink-muted text-sm">{translate("agents.description")}</p>
					{viewModel.narrowedBy && (
						<p className="flex gap-2 text-sm">
							<span>{viewModel.narrowedBy}</span>
							<CommandLink
								href={viewModel.clearHref}
								className="text-accent-strong hover:underline"
							>
								{translate("agents.clearFilter")}
							</CommandLink>
						</p>
					)}
				</header>
				<search aria-label={translate("agents.filter")}>
					<form
						key={viewModel.formKey}
						onSubmit={handlers.onFilter}
						className="flex flex-wrap items-end gap-3"
					>
						<label className="flex flex-col gap-1 text-sm">
							<span className="text-ink-muted">{translate("agents.filter.expertise")}</span>
							<Input name="expertise" defaultValue={viewModel.expertise} />
						</label>
						<label className="flex flex-col gap-1 text-sm">
							<span className="text-ink-muted">{translate("agents.filter.repo")}</span>
							<Input name="repo" defaultValue={viewModel.repo} />
						</label>
						<Button type="submit" variant="secondary">
							{translate("agents.filter.apply")}
						</Button>
					</form>
				</search>
				{viewModel.status === "loading" && (
					<p className="text-ink-muted">{translate("agents.loading")}</p>
				)}
				{viewModel.status === "failed" && (
					<div className="flex items-center gap-3">
						<p className="text-danger">{translate("agents.failed")}</p>
						<Button onClick={handlers.onRetry}>{translate("common.retry")}</Button>
					</div>
				)}
				{viewModel.status === "ready" &&
					(viewModel.agents.length === 0 ? (
						<p className="text-ink-muted">{translate("agents.empty")}</p>
					) : (
						<ul aria-label={translate("agents.title")} className="flex flex-col gap-1">
							{viewModel.agents.map((agent) => (
								<Selectable
									key={agent.id}
									selected={agent.id === viewModel.selectedId}
									onSelect={() => handlers.onSelect(agent.id)}
									className="flex items-center gap-2 rounded-control hover:bg-hover data-[selected=true]:bg-selected"
								>
									<CommandLink
										href={agent.href}
										className="flex min-w-0 flex-1 flex-col gap-0.5 px-3 py-2"
									>
										<span className="flex flex-wrap items-baseline gap-2">
											<span className="font-medium">{agent.name}</span>
											<span className="text-ink-muted text-sm">{agent.handle}</span>
										</span>
										{agent.onBehalfOf && (
											<span className="text-ink-muted text-sm">{agent.onBehalfOf}</span>
										)}
										{agent.expertise && (
											<span className="text-ink-muted text-xs">{agent.expertise}</span>
										)}
									</CommandLink>
									<CommandLink
										href={agent.previewHref}
										aria-label={translate("agents.summary.open", { name: agent.name })}
										className="mr-2 shrink-0 rounded-control px-2 py-1 text-accent-strong text-sm hover:underline"
									>
										{translate("agents.summary")}
									</CommandLink>
								</Selectable>
							))}
						</ul>
					))}
			</div>
			{viewModel.panel && (
				<SidePanel
					sheet
					aria-label={translate("agents.panel.title", { name: viewModel.panel.name })}
				>
					<div className="flex items-start justify-between gap-2">
						<div className="flex min-w-0 flex-col">
							<h2 className="truncate font-semibold">{viewModel.panel.name}</h2>
							<span className="text-ink-muted text-sm">{viewModel.panel.handle}</span>
						</div>
						<CommandLink
							href={viewModel.panel.closeHref}
							className="shrink-0 rounded-control px-2 py-1 text-ink-muted text-sm hover:bg-hover hover:text-ink"
						>
							{translate("agents.panel.close")}
						</CommandLink>
					</div>
					{viewModel.panel.onBehalfOf && (
						<p className="text-ink-muted text-sm">{viewModel.panel.onBehalfOf}</p>
					)}
					<SidePanelSection title={translate("profiles.about")}>
						<p className="text-sm">{viewModel.panel.description || translate("profiles.none")}</p>
					</SidePanelSection>
					<SidePanelSection title={translate("profiles.expertise")}>
						<p className="text-sm">{viewModel.panel.expertise || translate("profiles.none")}</p>
						{viewModel.panel.tags.length > 0 && (
							<p className="text-ink-muted text-xs">{viewModel.panel.tags.join(" · ")}</p>
						)}
					</SidePanelSection>
					<SidePanelSection title={translate("profiles.repos")}>
						<p className="text-sm">
							{viewModel.panel.repos.length > 0
								? viewModel.panel.repos.join(" · ")
								: translate("profiles.reposEmpty")}
						</p>
					</SidePanelSection>
					<CommandLink
						href={viewModel.panel.profileHref}
						className="text-accent-strong text-sm hover:underline"
					>
						{translate("agents.panel.profile")}
					</CommandLink>
				</SidePanel>
			)}
		</div>
	);
}
