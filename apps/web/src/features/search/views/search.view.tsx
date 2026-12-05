import { translate } from "@/core/i18n/translate";
import { Badge } from "@/shared/ui/badge";
import { Button } from "@/shared/ui/button";
import { CommandLink } from "@/shared/ui/command-link";
import { Icon } from "@/shared/ui/icon";
import { Input } from "@/shared/ui/input";
import { Selectable } from "@/shared/ui/selectable";
import type { SearchSnippetSegment } from "../types/search.types";
import { useSearchPage } from "../use-cases/use-search-page.use-case";

/** A snippet: the matches as `<mark>` elements, everything else as plain text. The server's text is never HTML here. */
function Snippet({ segments }: { segments: readonly SearchSnippetSegment[] }) {
	return (
		<p className="text-ink-muted text-sm">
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

/** Search (`/search?q=`): threads that match, each with the best matching message; opening one scrolls to it. */
export function SearchView({ query }: { query: string }) {
	const { viewModel, handlers } = useSearchPage(query);
	return (
		<div className="flex max-w-4xl flex-col gap-4">
			<header className="flex flex-col gap-1">
				<h1 className="font-semibold text-2xl">{translate("search.title")}</h1>
				<p className="text-ink-muted text-sm">{translate("search.description")}</p>
			</header>
			<form
				className="flex gap-2"
				onSubmit={(event) => {
					event.preventDefault();
					handlers.onSubmit();
				}}
			>
				<Input
					type="search"
					aria-label={translate("search.label")}
					placeholder={translate("search.placeholder")}
					value={viewModel.text}
					onChange={(event) => handlers.onTextChange(event.target.value)}
					className="flex-1"
				/>
				<Button type="submit" variant="primary">
					{translate("search.submit")}
				</Button>
			</form>
			{viewModel.chips.length > 0 && (
				<ul aria-label={translate("search.chips")} className="flex flex-wrap gap-2">
					{viewModel.chips.map((chip) => (
						<li key={chip.key}>
							<Badge tone="accent" className="gap-1.5 py-1 pr-1 pl-2.5 text-sm">
								<span>{chip.raw}</span>
								<button
									type="button"
									aria-label={translate("search.chip.remove", { chip: chip.raw })}
									title={translate("search.chip.remove", { chip: chip.raw })}
									onClick={() => handlers.onRemoveChip(chip.withoutQuery)}
									className="rounded-full p-0.5 hover:bg-hover focus-visible:outline-2 focus-visible:outline-focus"
								>
									<Icon name="close" className="size-3.5" />
								</button>
							</Badge>
						</li>
					))}
				</ul>
			)}
			{viewModel.state === "idle" && (
				<div className="flex flex-col gap-2 text-ink-muted text-sm">
					<p>{translate("search.idle")}</p>
					<ul className="flex list-disc flex-col gap-1 pl-5">
						<li>{translate("search.help.words")}</li>
						<li>{translate("search.help.in")}</li>
						<li>{translate("search.help.from")}</li>
						<li>{translate("search.help.dates")}</li>
						<li>{translate("search.help.is")}</li>
					</ul>
				</div>
			)}
			{viewModel.state === "loading" && (
				<p className="text-ink-muted">{translate("search.loading")}</p>
			)}
			{viewModel.state === "failed" && (
				<div className="flex items-center gap-3">
					<p className="text-danger">{translate("search.failed")}</p>
					<Button onClick={handlers.onRetry}>{translate("common.retry")}</Button>
				</div>
			)}
			{viewModel.state === "ready" && viewModel.hits.length === 0 && (
				<div className="flex flex-col gap-1">
					<p>{translate("search.empty", { query: viewModel.query })}</p>
					<p className="text-ink-muted text-sm">{translate("search.empty.hint")}</p>
				</div>
			)}
			{viewModel.hits.length > 0 && (
				<ul aria-label={translate("search.results")} className="flex flex-col gap-2">
					{viewModel.hits.map((hit) => (
						<Selectable
							key={hit.id}
							selected={hit.id === viewModel.selectedId}
							onSelect={() => handlers.onSelect(hit.id)}
							className="flex flex-col gap-1 rounded-panel border border-line bg-surface p-3 data-[selected=true]:bg-selected"
						>
							<div className="flex items-baseline gap-2">
								<CommandLink
									href={hit.path}
									className="min-w-0 truncate font-medium hover:underline"
								>
									{hit.title}
								</CommandLink>
								<Badge>{hit.where}</Badge>
							</div>
							<Snippet segments={hit.segments} />
							<p className="text-ink-muted text-xs">{hit.meta}</p>
						</Selectable>
					))}
				</ul>
			)}
			{viewModel.hasMore && (
				<Button
					variant="secondary"
					className="self-start"
					disabled={viewModel.loadingMore}
					onClick={handlers.onLoadMore}
				>
					{viewModel.loadingMore ? translate("search.loadingMore") : translate("search.loadMore")}
				</Button>
			)}
		</div>
	);
}
