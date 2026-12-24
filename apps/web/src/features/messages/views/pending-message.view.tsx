import { markdownLabels } from "@/core/i18n/markdown-labels";
import { translate } from "@/core/i18n/translate";
import { cx } from "@/shared/lib/cx";
import { Button } from "@/shared/ui/button";
import { Markdown } from "@/shared/ui/markdown";
import type { PendingMessageViewModel } from "../types/message.types";
import { AuthorView } from "./author.view";

/** A message on its way (dimmed), or one the hub refused: its problem, the hint, and retry or discard. */
export function PendingMessageView({
	message,
	onRetry,
	onDiscard,
}: {
	message: PendingMessageViewModel;
	onRetry: (clientId: string) => void;
	onDiscard: (clientId: string) => void;
}) {
	return (
		<article
			aria-label={message.author.label}
			aria-busy={!message.failed}
			data-unit={message.author.unit}
			data-author={message.author.kind}
			data-voice={message.author.voice}
			className={cx(
				"flex flex-col gap-1 border-(--unit) border-l-2 pl-3",
				!message.failed && "opacity-60",
			)}
		>
			<header className="flex flex-wrap items-center gap-x-2 text-sm">
				<AuthorView author={message.author} />
				<span className={cx("text-xs", message.failed ? "text-danger" : "text-ink-muted")}>
					{message.status}
				</span>
			</header>
			<Markdown body={message.body} labels={markdownLabels()} />
			{message.failed && (
				<div
					role="alert"
					className="flex flex-col gap-2 rounded-control bg-danger-soft p-2 text-sm"
				>
					{message.code && <code className="font-mono text-danger text-xs">{message.code}</code>}
					{message.hint && <span className="text-ink-muted">{message.hint}</span>}
					<div className="flex gap-2">
						<Button onClick={() => onRetry(message.clientId)}>{translate("chat.retry")}</Button>
						<Button variant="ghost" onClick={() => onDiscard(message.clientId)}>
							{translate("chat.discard")}
						</Button>
					</div>
				</div>
			)}
		</article>
	);
}
