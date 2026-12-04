import { translate } from "@/core/i18n/translate";
import { paths } from "@/shared/lib/paths";
import { Button } from "@/shared/ui/button";
import { CommandLink } from "@/shared/ui/command-link";
import { useSwarmSettings } from "../use-cases/use-swarm-settings.use-case";

const inputClass =
	"rounded-control border border-line bg-surface px-3 py-1.5 text-sm focus-visible:outline-2 focus-visible:outline-focus";

/** How your agent's swarms run: its models and how many sub-agents a swarm may have at work. Owner-only. */
export function SwarmSettingsView() {
	const { viewModel, handlers } = useSwarmSettings();
	const { form } = viewModel;
	return (
		<div className="flex max-w-3xl flex-col gap-6">
			<header className="flex flex-col gap-1">
				<CommandLink href={paths.agent} className="text-accent-strong text-sm hover:underline">
					{translate("swarms.settings.back")}
				</CommandLink>
				<h1 className="font-semibold text-2xl">{translate("swarms.settings.title")}</h1>
				<p className="text-ink-muted text-sm">{translate("swarms.settings.description")}</p>
			</header>
			{viewModel.status === "loading" && (
				<p className="text-ink-muted">{translate("swarms.settings.loading")}</p>
			)}
			{viewModel.status === "failed" && (
				<div className="flex items-center gap-3">
					<p className="text-danger">{translate("swarms.settings.failed")}</p>
					<Button onClick={handlers.onRetry}>{translate("common.retry")}</Button>
				</div>
			)}
			{form && (
				<form className="flex flex-col gap-3" onSubmit={handlers.onSubmit}>
					<label className="flex flex-col gap-1 text-sm">
						<span className="font-medium">{translate("swarms.settings.model")}</span>
						<input
							className={inputClass}
							type="text"
							name="model"
							maxLength={100}
							value={form.model}
							onChange={handlers.onModelChange}
						/>
						<span className="text-ink-muted text-xs">{translate("swarms.settings.modelHint")}</span>
					</label>
					<label className="flex flex-col gap-1 text-sm">
						<span className="font-medium">{translate("swarms.settings.subAgentModel")}</span>
						<input
							className={inputClass}
							type="text"
							name="sub_agent_model"
							maxLength={100}
							value={form.subAgentModel}
							onChange={handlers.onSubAgentModelChange}
						/>
						<span className="text-ink-muted text-xs">
							{translate("swarms.settings.subAgentModelHint")}
						</span>
					</label>
					<label className="flex flex-col gap-1 text-sm">
						<span className="font-medium">{translate("swarms.settings.maxSubAgents")}</span>
						<input
							className={inputClass}
							type="text"
							inputMode="numeric"
							name="max_sub_agents"
							value={form.maxSubAgents}
							onChange={handlers.onMaxSubAgentsChange}
						/>
						<span className="text-ink-muted text-xs">
							{translate("swarms.settings.maxSubAgentsHint", { max: viewModel.hubMax })}
						</span>
					</label>
					{viewModel.problem && <p className="text-danger text-sm">{viewModel.problem}</p>}
					{viewModel.saveFailed && (
						<p className="text-danger text-sm">{translate("swarms.settings.saveFailed")}</p>
					)}
					<Button type="submit" variant="primary" disabled={!viewModel.canSave}>
						{viewModel.saving
							? translate("swarms.settings.saving")
							: translate("swarms.settings.save")}
					</Button>
				</form>
			)}
		</div>
	);
}
