import { markdownLabels } from "@/core/i18n/markdown-labels";
import { translate } from "@/core/i18n/translate";
import { cx } from "@/shared/lib/cx";
import { Button } from "@/shared/ui/button";
import { Markdown } from "@/shared/ui/markdown";
import type { PendingMessageViewModel } from "../use-cases/message.view-model";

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
			aria-label={message.author}
			aria-busy={!message.failed}
			className={cx("flex flex-col gap-1", !message.failed && "opacity-60")}
		>
			<header className="flex flex-wrap items-baseline gap-x-2 text-sm">
				<span className="font-medium">{message.author}</span>
				<span className="text-ink-muted">{message.handle}</span>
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
