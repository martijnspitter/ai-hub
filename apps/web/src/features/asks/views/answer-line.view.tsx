import { markdownLabels } from "@/core/i18n/markdown-labels";
import { translate } from "@/core/i18n/translate";
import { CommandLink } from "@/shared/ui/command-link";
import { Markdown } from "@/shared/ui/markdown";
import type { AnswerLineViewModel } from "../types/ask.types";

/**
 * What the message answers (#387). `line`: "↳ answer to <question>: <label>", the question linking to its card; `reply`:
 * only the small "↳ answers <question>" link, the person's own words follow as the body. A deleted question has no link.
 */
export function AnswerLineView({ answer }: { answer: AnswerLineViewModel }) {
	const byReply = answer.mode === "reply";
	const lead = translate(byReply ? "answer.answers" : "answer.to");
	return (
		<>
			<p
				data-testid="answer-line"
				className={byReply ? "text-ink-muted text-xs" : "text-ink-muted text-sm"}
			>
				<span aria-hidden="true">{translate("answer.arrow")}</span>
				{answer.question === "" ? (
					<span>{translate(byReply ? "answer.answersDeleted" : "answer.toDeleted")}</span>
				) : (
					<>
						<span>{lead}</span>
						{answer.path === "" ? (
							<em>{answer.question}</em>
						) : (
							<CommandLink
								href={answer.path}
								title={translate("answer.goToQuestion")}
								className="rounded-control underline decoration-line underline-offset-2 hover:text-ink hover:decoration-current focus-visible:outline-2 focus-visible:outline-focus"
							>
								<em>{answer.question}</em>
							</CommandLink>
						)}
					</>
				)}
				{!byReply && (
					<>
						<span>{translate("answer.separator")}</span>
						<strong className="font-semibold text-ink">{answer.label}</strong>
					</>
				)}
			</p>
			{answer.note && (
				<blockquote data-testid="answer-note" className="border-line border-l-2 pl-3 text-sm">
					<Markdown body={answer.note} labels={markdownLabels()} />
				</blockquote>
			)}
		</>
	);
}
