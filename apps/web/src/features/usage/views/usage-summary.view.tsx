import { translate } from "@/core/i18n/translate";
import { Button } from "@/shared/ui/button";
import { useUsageSummary } from "../use-cases/use-usage-summary.use-case";

/** The week's usage of your agent in total, on the work page; it also reads the usage the lines below it show. */
export function UsageSummaryView() {
	const { viewModel, handlers } = useUsageSummary();
	const { total } = viewModel;
	return (
		<section
			aria-label={translate("usage.summary.title")}
			className="flex flex-col gap-2"
			data-testid="usage-summary"
		>
			<h2 className="font-semibold text-lg">{translate("usage.summary.title")}</h2>
			{viewModel.status === "loading" && (
				<p className="text-ink-muted text-sm">{translate("usage.loading")}</p>
			)}
			{viewModel.status === "failed" && (
				<div className="flex items-center gap-3">
					<p className="text-danger text-sm">{translate("usage.failed")}</p>
					<Button onClick={handlers.onRetry}>{translate("common.retry")}</Button>
				</div>
			)}
			{total && (
				<p className="flex flex-wrap gap-x-3 text-sm">
					<span>{total.tokens}</span>
					{total.cache && <span className="text-ink-muted">{total.cache}</span>}
					<span>{total.cost}</span>
					<span className="text-ink-muted">{total.turns}</span>
				</p>
			)}
		</section>
	);
}
