import { translate } from "@/core/i18n/translate";
import { Badge } from "@/shared/ui/badge";
import { Button } from "@/shared/ui/button";
import type { DiffCardViewModel } from "../types/diff-card.types";
import { useDiffCard } from "../use-cases/use-diff-card.use-case";

/** The pure card: a summary of the diff and the button that opens it. The workshop draws it with samples. */
export function DiffCardBodyView({
	card,
	onOpen,
}: {
	card: DiffCardViewModel;
	onOpen: () => void;
}) {
	return (
		<section
			data-card="diff@1"
			aria-label={translate("card.diff")}
			className="flex max-w-xl flex-col rounded-panel border border-line bg-surface-sunken text-sm"
		>
			<header className="flex items-center justify-between gap-2 border-line border-b px-3 py-2">
				<p className="min-w-0 truncate font-medium">{card.heading}</p>
				<Badge>{card.version}</Badge>
			</header>
			<ul className="flex flex-col px-3 py-1.5 font-mono text-xs">
				{card.rows.map((row) => (
					<li key={row.key} className="flex min-h-6 items-center gap-2">
						<span role="img" aria-label={row.status.label} className="w-3 text-ink-muted">
							{row.status.letter}
						</span>
						<span className="min-w-0 flex-1 truncate">{row.path}</span>
						<span className="shrink-0 text-ink-muted">{row.counts}</span>
					</li>
				))}
				{card.more && <li className="py-1 text-right text-ink-muted">{card.more}</li>}
			</ul>
			<footer className="flex flex-wrap items-center justify-between gap-2 border-line border-t px-3 py-2">
				<span className="text-ink-muted text-xs">{card.summary}</span>
				<Button variant="primary" onClick={onOpen} className="max-md:min-h-11">
					{card.openLabel}
				</Button>
			</footer>
		</section>
	);
}

/** The `diff@1` card (ADR-0036): the thread's summary of a diff and the way in; its hunks are in the artifact. */
export function DiffCardView({ card }: { card: DiffCardViewModel }) {
	const { viewModel, handlers } = useDiffCard(card);
	return <DiffCardBodyView card={viewModel} onOpen={handlers.onOpen} />;
}
