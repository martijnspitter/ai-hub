import { Button } from "@/shared/ui/button";
import { WorkingIndicator } from "@/shared/ui/working-indicator";
import type { IndicatorLineViewModel } from "../types/activity.types";

/** One agent's line: a quiet mark, its sentence, and for a failed turn the way to try again. */
export function ActivityLineView({
	line,
	onTryAgain,
}: {
	line: IndicatorLineViewModel;
	onTryAgain: (handle: string) => void;
}) {
	const failed = line.kind === "failed";
	const stalled = line.kind === "stalled";
	return (
		<li
			data-state={line.kind}
			className={`flex items-center gap-2 text-sm ${failed ? "text-danger" : "text-ink-muted"}`}
		>
			<span
				aria-hidden="true"
				className={`size-2 shrink-0 rounded-full ${failed ? "bg-danger" : stalled ? "bg-warning" : "animate-pulse bg-accent"}`}
			/>
			{line.kind === "working" ? (
				<WorkingIndicator
					before={line.before}
					verbs={line.verbs}
					after={line.after}
					fallback={line.text}
					since={line.since}
					formatElapsed={line.formatElapsed}
				/>
			) : (
				<span>{line.text}</span>
			)}
			{line.queued && <span data-testid="activity-queued">{line.queued}</span>}
			{line.note && <span className="text-ink-muted">{line.note}</span>}
			{failed && (
				<Button variant="ghost" onClick={() => onTryAgain(line.handle)}>
					{line.tryAgainLabel}
				</Button>
			)}
		</li>
	);
}
