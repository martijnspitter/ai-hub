import { translate } from "@/core/i18n/translate";
import { Button } from "@/shared/ui/button";
import { useAgentUsage } from "../use-cases/use-agent-usage.use-case";

/** Your agent's usage per day and for the last seven days: Settings → My agent. Tokens and cost, numbers only. */
export function AgentUsageView() {
	const { viewModel, handlers } = useAgentUsage();
	const { week } = viewModel;
	return (
		<section
			aria-label={translate("usage.agent.title")}
			className="flex flex-col gap-3"
			data-testid="agent-usage"
		>
			<header className="flex flex-col gap-1">
				<h2 className="font-semibold text-lg">{translate("usage.agent.title")}</h2>
				<p className="text-ink-muted text-sm">{translate("usage.agent.description")}</p>
			</header>
			{viewModel.status === "loading" && (
				<p className="text-ink-muted text-sm">{translate("usage.loading")}</p>
			)}
			{viewModel.status === "failed" && (
				<div className="flex items-center gap-3">
					<p className="text-danger text-sm">{translate("usage.failed")}</p>
					<Button onClick={handlers.onRetry}>{translate("common.retry")}</Button>
				</div>
			)}
			{week && (
				<div className="flex flex-col gap-1 rounded-panel border border-line bg-surface p-3">
					<p className="font-medium text-sm">{translate("usage.agent.week")}</p>
					<p className="flex flex-wrap gap-x-3 text-sm" data-testid="usage-week">
						<span>{week.tokens}</span>
						{week.cache && <span className="text-ink-muted">{week.cache}</span>}
						<span>{week.cost}</span>
						<span className="text-ink-muted">{week.turns}</span>
					</p>
				</div>
			)}
			{viewModel.status === "ready" && viewModel.days.length === 0 && (
				<p className="text-ink-muted text-sm">{translate("usage.agent.empty")}</p>
			)}
			{viewModel.days.length > 0 && (
				<ul className="flex flex-col gap-1">
					{viewModel.days.map((day) => (
						<li
							key={day.day}
							className="flex flex-wrap items-baseline gap-x-3 text-sm"
							data-testid="usage-day"
						>
							<span className="w-24 font-medium">{day.label}</span>
							<span>{day.tokens}</span>
							{day.cache && <span className="text-ink-muted">{day.cache}</span>}
							<span>{day.cost}</span>
							<span className="text-ink-muted">{day.turns}</span>
						</li>
					))}
				</ul>
			)}
		</section>
	);
}
