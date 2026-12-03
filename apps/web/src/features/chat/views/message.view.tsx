import { markdownLabels } from "@/core/i18n/markdown-labels";
import { translate } from "@/core/i18n/translate";
import { Badge } from "@/shared/ui/badge";
import { Markdown } from "@/shared/ui/markdown";
import type { ApprovalHandlers } from "../types/card.types";
import type { MessageViewModel } from "../types/message.types";
import { CardView } from "./card.view";

/**
 * One message as a block (no bubble): its header with provenance, author (@handle) · harness · label · time, then the
 * body as Markdown and its cards. A message that continues the one before it shares that one's header (#159).
 */
export function MessageView({
	message,
	approval,
}: {
	message: MessageViewModel;
	approval: ApprovalHandlers;
}) {
	return (
		<article aria-label={message.author} className="flex flex-col gap-1">
			{!message.continued && (
				<header className="flex flex-wrap items-baseline gap-x-2 gap-y-0.5 text-sm">
					<span className="font-medium">{message.author}</span>
					<span className="text-ink-muted">{message.handle}</span>
					{message.isAgent && <Badge tone="accent">{translate("message.agent")}</Badge>}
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
					<Markdown body={message.body} labels={markdownLabels()} />
					{message.cards.map((card) => (
						<CardView key={card.key} card={card} approval={approval} />
					))}
				</>
			)}
		</article>
	);
}
