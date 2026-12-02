import { markdownLabels } from "@/core/i18n/markdown-labels";
import { translate } from "@/core/i18n/translate";
import { ApprovalCard } from "@/shared/ui/approval-card";
import { ChartCard } from "@/shared/ui/chart-card";
import { FactsCard } from "@/shared/ui/facts-card";
import { LinkCard } from "@/shared/ui/link-card";
import { StatusCard } from "@/shared/ui/status-card";
import { TableCard } from "@/shared/ui/table-card";
import type { ApprovalHandlers, CardViewModel } from "../use-cases/card.view-model";

/**
 * A message's card, drawn by the design-system component for its type@version (ADR-0026). An approval card's buttons
 * call `approval`.
 */
export function CardView({ card, approval }: { card: CardViewModel; approval: ApprovalHandlers }) {
	switch (card.kind) {
		case "approval@1":
			return (
				<ApprovalCard
					aria-label={translate("card.approval")}
					state={card.state.label}
					tone={card.state.tone}
					asked={card.asked}
					consequence={card.consequence}
					options={card.options}
					status={card.status}
					confirming={card.confirming}
					labels={{
						answers: translate("card.approval.answers"),
						cantUndo: translate("card.approval.cantUndo"),
						confirmYes: translate("card.approval.confirmYes"),
						confirmNo: translate("card.approval.confirmNo"),
					}}
					onAnswer={(answer, confirm) => approval.onAnswer(card.askId, answer, confirm)}
					onConfirm={approval.onConfirmAnswer}
					onCancel={approval.onCancelAnswer}
				/>
			);
		case "facts@1":
			return <FactsCard aria-label={translate("card.facts")} title={card.title} rows={card.rows} />;
		case "status@1":
			return (
				<StatusCard
					aria-label={translate("card.status")}
					title={card.title}
					state={card.state}
					tone={card.tone}
					steps={card.steps}
					link={card.link}
				/>
			);
		case "link@1":
			return (
				<LinkCard
					aria-label={translate("card.link")}
					kind={card.linkKind}
					where={card.where}
					title={card.title}
					url={card.url}
					state={card.state}
				/>
			);
		case "table@1":
			return (
				<TableCard
					aria-label={translate("card.table")}
					caption={card.caption}
					columns={card.columns}
					rows={card.rows}
				/>
			);
		case "chart@1":
			return (
				<ChartCard
					aria-label={translate("card.chart")}
					title={card.title}
					summary={card.summary}
					spec={card.spec}
					labels={markdownLabels()}
				/>
			);
	}
}
