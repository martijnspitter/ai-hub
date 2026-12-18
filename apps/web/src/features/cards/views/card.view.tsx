import { markdownLabels } from "@/core/i18n/markdown-labels";
import { translate } from "@/core/i18n/translate";
import { CommandResultCardView } from "@/features/command-runs";
import { DesignCardView } from "@/features/designs";
import { DiffCardView } from "@/features/diff-card";
import type { ApprovalHandlers, CardViewModel } from "../types/card.types";
import { ApprovalCardView } from "./approval-card.view";
import { ChartCardView } from "./chart-card.view";
import { ExternalEventCardView } from "./external-event-card.view";
import { FactsCardView } from "./facts-card.view";
import { HandoffCardView } from "./handoff-card.view";
import { LinkCardView } from "./link-card.view";
import { StatusNoteView } from "./status-note.view";
import { TableCardView } from "./table-card.view";

/**
 * A message's card, drawn by the design-system component for its type@version (ADR-0026). An approval card's buttons
 * call `approval`.
 */
export function CardView({ card, approval }: { card: CardViewModel; approval: ApprovalHandlers }) {
	switch (card.kind) {
		case "approval@1":
			return (
				<ApprovalCardView
					aria-label={translate("card.approval")}
					state={card.state.label}
					tone={card.state.tone}
					asked={card.asked}
					consequence={card.consequence}
					options={card.options}
					status={card.status}
					confirming={card.confirming}
					note={card.note}
					askContext={card.askContext}
					answerNote={card.answerNote}
					onToggleContext={() =>
						approval.onToggleContext(card.askId, card.askContext?.expanded === true)
					}
					labels={{
						answers: translate("card.approval.answers"),
						cantUndo: translate("card.approval.cantUndo"),
						confirmYes: translate("card.approval.confirmYes"),
						confirmNo: translate("card.approval.confirmNo"),
						addNote: translate("card.approval.addNote"),
						answerNote: translate("card.approval.answerNote"),
						markdown: markdownLabels(),
					}}
					onOpenNote={() => approval.onOpenNote(card.askId)}
					onChangeNote={(text) => approval.onChangeNote(card.askId, text)}
					onAnswer={(answer, confirm) =>
						approval.onAnswer(card.askId, answer, confirm, card.note?.text)
					}
					onConfirm={approval.onConfirmAnswer}
					onCancel={approval.onCancelAnswer}
				/>
			);
		case "handoff@1":
			return (
				<HandoffCardView
					aria-label={translate("card.handoff")}
					title={card.title}
					state={card.state.label}
					tone={card.state.tone}
					what={card.what}
					repo={card.repo}
					mode={card.mode}
					steps={card.steps}
					summary={card.summary}
					pullRequest={card.pullRequest}
					labels={{
						steps: translate("card.handoff.steps"),
						pullRequest: translate("card.handoff.pullRequest"),
					}}
				/>
			);
		case "facts@1":
			return (
				<FactsCardView aria-label={translate("card.facts")} title={card.title} rows={card.rows} />
			);
		case "status@1":
			return <StatusNoteView href={card.overviewHref} label={translate("card.status.retired")} />;
		case "link@1":
			return (
				<LinkCardView
					aria-label={translate("card.link")}
					kind={card.linkKind}
					where={card.where}
					title={card.title}
					url={card.url}
					state={card.state}
				/>
			);
		case "external_event@1":
			return (
				<ExternalEventCardView
					aria-label={translate("card.external", { source: card.source })}
					icon={card.icon}
					line={card.line}
					tag={card.tag}
					comment={card.comment}
					title={card.title}
					withheld={card.withheld}
					url={card.url}
				/>
			);
		case "table@1":
			return (
				<TableCardView
					aria-label={translate("card.table")}
					caption={card.caption}
					columns={card.columns}
					rows={card.rows}
				/>
			);
		case "command_result@1":
			return <CommandResultCardView messageId={card.messageId} body={card.body} />;
		case "design@1":
			return <DesignCardView entries={card.entries} />;
		case "diff@1":
			return <DiffCardView card={card.card} />;
		case "chart@1":
			return (
				<ChartCardView
					aria-label={translate("card.chart")}
					title={card.title}
					summary={card.summary}
					spec={card.spec}
					labels={markdownLabels()}
				/>
			);
	}
}
