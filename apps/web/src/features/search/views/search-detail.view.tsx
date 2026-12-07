import type { CommandViewItem } from "@/core/actions/command-view";
import { translate } from "@/core/i18n/translate";
import type { SearchSnippetSegment } from "../types/search.types";
import { useSearchDetail } from "../use-cases/use-search-detail.use-case";

/** A snippet: the matches as `<mark>` elements, everything else as plain text. The server's text is never HTML here. */
function Snippet({ segments }: { segments: readonly SearchSnippetSegment[] }) {
	return (
		<p className="text-sm">
			{segments.map((segment, index) =>
				segment.mark ? (
					// biome-ignore lint/suspicious/noArrayIndexKey: segments are positions in one string, they never reorder
					<mark key={index} className="rounded-sm bg-accent-soft px-0.5 font-semibold text-ink">
						{segment.text}
					</mark>
				) : (
					// biome-ignore lint/suspicious/noArrayIndexKey: segments are positions in one string, they never reorder
					<span key={index}>{segment.text}</span>
				),
			)}
		</p>
	);
}

function Around({ author, text }: { author: string; text: string }) {
	return (
		<div className="flex flex-col gap-0.5 text-ink-muted">
			<p className="font-medium text-xs">{author}</p>
			<p className="line-clamp-3 text-sm">{text}</p>
		</div>
	);
}

/** The search view's detail pane: the best matching message with its context, the match highlighted. */
export function SearchDetailView({ item }: { item: CommandViewItem }) {
	// A recent thread (the idle state) has no match to show: only its title.
	return item.detail ? (
		<MatchDetail item={item} />
	) : (
		<section aria-label={translate("search.detail.label")} className="p-4">
			<h2 className="font-semibold text-sm">{item.label}</h2>
		</section>
	);
}

function MatchDetail({ item }: { item: CommandViewItem }) {
	const { viewModel } = useSearchDetail(item.detail);
	return (
		<section aria-label={translate("search.detail.label")} className="flex flex-col gap-3 p-4">
			<h2 className="font-semibold text-sm">{item.label}</h2>
			{viewModel.loading && <p className="text-ink-muted text-sm">{translate("search.loading")}</p>}
			{viewModel.failed && (
				<p className="text-danger text-sm">{translate("search.detail.failed")}</p>
			)}
			{viewModel.before.map((message) => (
				<Around key={message.id} author={message.author} text={message.text} />
			))}
			{viewModel.match && (
				<div className="flex flex-col gap-0.5 rounded-control border border-line bg-selected p-2">
					<p className="font-medium text-xs">{viewModel.match.author}</p>
					<Snippet segments={viewModel.match.segments} />
				</div>
			)}
			{viewModel.after.map((message) => (
				<Around key={message.id} author={message.author} text={message.text} />
			))}
		</section>
	);
}
