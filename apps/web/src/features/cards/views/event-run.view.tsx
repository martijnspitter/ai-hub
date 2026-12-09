import { cx } from "@/shared/lib/cx";
import type { ApprovalHandlers, EventLineViewModel, EventRunRow } from "../types/card.types";
import { CardView } from "./card.view";

const lineClass =
	"data-[focused=true]:rounded-control data-[focused=true]:bg-selected data-[focused=true]:outline-2 data-[focused=true]:outline-focus data-[focused=true]:outline-offset-4";

function Line({
	line,
	approval,
	focusedId,
	className,
}: {
	line: EventLineViewModel;
	approval: ApprovalHandlers;
	focusedId: string;
	className?: string;
}) {
	return (
		<li
			data-focus-id={line.id}
			data-focused={line.id === focusedId}
			className={cx(lineClass, "pl-3", className)}
		>
			{line.cards.map((card) => (
				<CardView key={card.key} card={card} approval={approval} />
			))}
		</li>
	);
}

/**
 * Event lines from an outside system in a thread (#636): compact, no author, apart from the people's messages. A long
 * run is one folded line ("5 events from GitHub") that opens them; it opens by itself on the one a link points at.
 */
export function EventRunView({
	run: { label, folded, lines },
	approval,
	focusedId,
}: {
	run: Extract<EventRunRow<EventLineViewModel>, { kind: "events" }>;
	approval: ApprovalHandlers;
	focusedId: string;
}) {
	if (!folded) {
		return lines.map((line) => (
			<Line key={line.id} line={line} approval={approval} focusedId={focusedId} className="mt-1" />
		));
	}
	return (
		<li data-testid="event-run" className="mt-1 pl-3">
			<details open={lines.some((line) => line.id === focusedId)}>
				<summary className="cursor-pointer text-ink-muted text-xs hover:text-ink">{label}</summary>
				<ol className="mt-1 flex flex-col gap-1">
					{lines.map((line) => (
						<Line key={line.id} line={line} approval={approval} focusedId={focusedId} />
					))}
				</ol>
			</details>
		</li>
	);
}
