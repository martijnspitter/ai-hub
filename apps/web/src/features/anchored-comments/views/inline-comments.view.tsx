import { markdownLabels } from "@/core/i18n/markdown-labels";
import { translate } from "@/core/i18n/translate";
import { Badge } from "@/shared/ui/badge";
import { CommandLink } from "@/shared/ui/command-link";
import { Markdown } from "@/shared/ui/markdown";
import type {
	DiffCommentHandlers,
	DiffCommentsViewModel,
	InlineThreadViewModel,
	PlaceCommentsViewModel,
} from "../types/anchored-comments.types";
import { CommentBoxView } from "./comment-box.view";

/** One thread under a line: who said what, a question and the answer to it. */
function InlineThreadView({ thread }: { thread: InlineThreadViewModel }) {
	return (
		<section
			aria-label={translate("anchored.thread.label", { place: thread.label })}
			data-inline-thread
			className="my-1 flex flex-col gap-2 rounded-panel border border-line bg-panel p-2.5 text-ink"
		>
			<p className="text-ink-muted text-xs">{thread.label}</p>
			{thread.comments.map((comment) => (
				<article key={comment.id} className="flex flex-col gap-0.5">
					<header className="flex flex-wrap items-center gap-x-2 text-xs">
						<span className="font-semibold text-ink text-sm">{comment.author}</span>
						{comment.agent && <Badge tone="accent">{translate("anchored.agent")}</Badge>}
						<time className="text-ink-muted">{comment.time}</time>
					</header>
					<Markdown body={comment.body} repo={null} labels={markdownLabels()} />
				</article>
			))}
		</section>
	);
}

/** What sits under a line or under a hunk's `@@`: the threads on it, a note of older versions' comments, the box. */
export function PlaceCommentsView({
	place,
	handlers,
}: {
	place: PlaceCommentsViewModel;
	handlers: Pick<
		DiffCommentHandlers,
		"onChangeDraft" | "onFocusBox" | "onAsk" | "onComment" | "onCancel"
	>;
}) {
	return (
		<div className="flex flex-col px-2 py-1">
			{place.threads.map((thread) => (
				<InlineThreadView key={thread.key} thread={thread} />
			))}
			{place.older.map((older) => (
				<p key={older.key} data-older-comments className="py-0.5 text-ink-muted text-xs">
					<CommandLink href={older.href} className="text-accent-strong hover:underline">
						{older.text}
					</CommandLink>
				</p>
			))}
			{place.box && <CommentBoxView box={place.box} handlers={handlers} />}
		</div>
	);
}

/** Comments of older versions whose line is not the same any more: listed, with the way back to where they were made. */
export function OutdatedCommentsView({ comments }: { comments: DiffCommentsViewModel }) {
	const { outdatedTitle: title, outdated: threads } = comments;
	if (threads.length === 0) {
		return null;
	}
	return (
		<section aria-label={title} data-outdated-comments className="flex flex-col gap-2">
			<h2 className="px-1 font-medium text-ink-muted text-xs uppercase tracking-wide">{title}</h2>
			{threads.map((thread) => (
				<div
					key={thread.key}
					className="flex flex-col rounded-panel border border-line bg-surface px-2 py-1"
				>
					<p className="flex flex-wrap items-center gap-x-2 pt-1 font-mono text-ink-muted text-xs">
						<span>{thread.where}</span>
						<CommandLink
							href={thread.href}
							className="font-sans text-accent-strong hover:underline"
						>
							{translate("anchored.outdated.open")}
						</CommandLink>
					</p>
					<InlineThreadView thread={thread} />
				</div>
			))}
		</section>
	);
}
