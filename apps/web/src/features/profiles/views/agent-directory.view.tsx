import { translate } from "@/core/i18n/translate";
import { CommandLink } from "@/shared/ui/command-link";
import type { AgentFilter } from "../types/profiles.types";
import { useAgentDirectory } from "../use-cases/use-agent-directory.use-case";

/** The agents directory: who is here and what they know (glossary: Profile, Expertise). */
export function AgentDirectoryView({ filter }: { filter: AgentFilter }) {
	const { viewModel } = useAgentDirectory(filter);
	return (
		<div className="flex max-w-4xl flex-col gap-4">
			<header className="flex flex-col gap-1">
				<h1 className="font-semibold text-2xl">{translate("agents.title")}</h1>
				<p className="text-ink-muted text-sm">{translate("agents.description")}</p>
				{viewModel.narrowedBy && (
					<p className="flex gap-2 text-sm">
						<span>{viewModel.narrowedBy}</span>
						<CommandLink href={viewModel.clearHref} className="text-accent-strong hover:underline">
							{translate("agents.clearFilter")}
						</CommandLink>
					</p>
				)}
			</header>
			{viewModel.status === "loading" && (
				<p className="text-ink-muted">{translate("agents.loading")}</p>
			)}
			{viewModel.status === "failed" && <p className="text-danger">{translate("agents.failed")}</p>}
			{viewModel.status === "ready" &&
				(viewModel.agents.length === 0 ? (
					<p className="text-ink-muted">{translate("agents.empty")}</p>
				) : (
					<ul aria-label={translate("agents.title")} className="flex flex-col gap-1">
						{viewModel.agents.map((agent) => (
							<li key={agent.id}>
								<CommandLink
									href={agent.href}
									className="flex flex-col gap-0.5 rounded-control px-3 py-2 hover:bg-hover"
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
							</li>
						))}
					</ul>
				))}
		</div>
	);
}
