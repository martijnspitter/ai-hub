import { markdownLabels } from "@/core/i18n/markdown-labels";
import { translate } from "@/core/i18n/translate";
import { QuoteView } from "@/features/anchored-comments";
import { AnswerLineView } from "@/features/asks";
import type { ApprovalHandlers } from "@/features/cards";
import { CardView } from "@/features/cards";
import { Markdown } from "@/shared/ui/markdown";
import type { MessageViewModel, ReactionHandlers } from "../types/message.types";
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
					{message.scheduledFor && (
						<span className="text-ink-muted text-xs">{message.scheduledFor}</span>
					)}
					{message.edited && <span className="text-ink-muted text-xs">{message.edited}</span>}
				</header>
			)}
			{message.continued && (message.scheduledFor || message.edited) && (
				<span className="flex flex-wrap gap-x-2 text-ink-muted text-xs">
					{message.scheduledFor && <span>{message.scheduledFor}</span>}
					{message.edited && <span>{message.edited}</span>}
				</span>
			)}
			{message.deleted ? (
				<p className="text-ink-muted text-sm italic">{message.deleted}</p>
			) : (
				<>
					{message.quote && <QuoteView quote={message.quote} />}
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
