import { markdownLabels } from "@/core/i18n/markdown-labels";
import { translate } from "@/core/i18n/translate";
import type { ApprovalHandlers } from "@/features/cards";
import { CardView } from "@/features/cards";
import { CommandLink } from "@/shared/ui/command-link";
import { Markdown } from "@/shared/ui/markdown";
import type {
	AnswerLineViewModel,
	MessageViewModel,
	ReactionHandlers,
} from "../types/message.types";
import { AuthorView } from "./author.view";
import { MessageReactionsView } from "./message-reactions.view";

/**
 * One message as a block (no bubble): its header (who wrote it, provenance, time), then the body as Markdown and its
 * cards. A left rule in the author's unit colour ties a person's and their agent's messages together (#160); a message
 * that continues the one before it shares that one's header (#159).
 */
export function MessageView({
	message,
	approval,
	repo,
	reactions,
	reacting = false,
}: {
	message: MessageViewModel;
	approval: ApprovalHandlers;
	/** The thread's repo: a bare `#12` links to it (#267). */
	repo?: string | null;
	/** What reactions can do (#359); without it (the timeline) reactions aren't shown. */
	reactions?: ReactionHandlers;
	/** Its reaction picker is open. */
	reacting?: boolean;
}) {
	return (
		<article
			aria-label={message.author.label}
			data-unit={message.author.unit}
			data-author={message.author.kind}
			data-voice={message.author.voice}
			className={
				message.continued
					? "group relative flex flex-col gap-1 border-(--unit) border-l-2 pt-1.5 pl-3 data-[voice=agent]:[&>header]:text-[0.8125rem]"
					: "group relative flex flex-col gap-1 border-(--unit) border-l-2 pl-3 data-[voice=agent]:[&>header]:text-[0.8125rem]"
			}
		>
			{!message.continued && (
				<header className="flex flex-wrap items-center gap-x-2 gap-y-0.5 text-sm">
					<AuthorView author={message.author} />
					{message.author.onBehalfOf && (
						<span className="text-ink-muted">{message.author.onBehalfOf}</span>
					)}
					{message.provenance && (
						<span className="text-ink-muted" title={translate("message.provenanceLabel")}>
							{message.provenance}
						</span>
					)}
					<time className="text-ink-muted text-xs">{message.time}</time>
					{message.edited && <span className="text-ink-muted text-xs">{message.edited}</span>}
				</header>
			)}
			{message.continued && message.edited && (
				<span className="text-ink-muted text-xs">{message.edited}</span>
			)}
			{message.deleted ? (
				<p className="text-ink-muted text-sm italic">{message.deleted}</p>
			) : (
				<>
					{message.answer && <AnswerLineView answer={message.answer} />}
					{message.answer?.mode !== "line" && (
						<Markdown body={message.body} repo={repo ?? null} labels={markdownLabels()} />
					)}
					{message.cards.map((card) => (
						<CardView key={card.key} card={card} approval={approval} />
					))}
					{reactions && (
						<MessageReactionsView message={message} reacting={reacting} handlers={reactions} />
					)}
				</>
			)}
		</article>
	);
}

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
