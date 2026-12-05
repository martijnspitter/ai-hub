import { useEffect, useState } from "react";
import { cx } from "../lib/cx";

/** The verb changes this often, with the design language's base duration (160 ms) as its fade. */
export const VERB_INTERVAL_MS = 3000;
const FADE_MS = 160;

/** Whether the person asked for less motion; follows the setting while the page is open. */
function usePrefersReducedMotion(): boolean {
	const [reduced, setReduced] = useState(
		() =>
			typeof window !== "undefined" &&
			window.matchMedia("(prefers-reduced-motion: reduce)").matches,
	);
	useEffect(() => {
		const query = window.matchMedia("(prefers-reduced-motion: reduce)");
		const change = () => setReduced(query.matches);
		query.addEventListener("change", change);
		return () => query.removeEventListener("change", change);
	}, []);
	return reduced;
}

export interface WorkingIndicatorProps {
	/** "Anna's agent is ": the sentence up to the verb (already translated). */
	readonly before: string;
	/** The verbs, in this turn's order; the shown one changes every few seconds. */
	readonly verbs: readonly string[];
	/** "…": what follows the verb. */
	readonly after: string;
	/** What reduced motion shows instead of the rotating verb: "Anna's agent is working…". */
	readonly fallback: string;
	/** When the turn began (RFC 3339): how long it has been going is shown after the sentence. */
	readonly since: string;
	/** The clock as shown after the sentence, already translated: " · 24s". */
	readonly formatElapsed: (seconds: number) => string;
	readonly className?: string;
}

/**
 * "Anna's agent is *pondering*… · 24s": a sentence whose verb rotates through a list, fading (160 ms), with the time the
 * turn has been going. It is DOM and timer behaviour, so it lives here and not in a use case; the use case gives it
 * the words. With `prefers-reduced-motion` nothing rotates and the clock stands still on the fallback sentence.
 */
export function WorkingIndicator({
	before,
	verbs,
	after,
	fallback,
	since,
	formatElapsed,
	className,
}: WorkingIndicatorProps) {
	const reduced = usePrefersReducedMotion();
	const [index, setIndex] = useState(0);
	const [visible, setVisible] = useState(true);
	const [now, setNow] = useState(() => Date.now());

	useEffect(() => {
		if (reduced || verbs.length < 2) {
			return;
		}
		let swap: ReturnType<typeof setTimeout> | undefined;
		const rotate = setInterval(() => {
			setVisible(false);
			swap = setTimeout(() => {
				setIndex((i) => i + 1);
				setVisible(true);
			}, FADE_MS);
		}, VERB_INTERVAL_MS);
		return () => {
			clearInterval(rotate);
			clearTimeout(swap);
		};
	}, [reduced, verbs.length]);

	useEffect(() => {
		if (reduced) {
			return;
		}
		const tick = setInterval(() => setNow(Date.now()), 1000);
		return () => clearInterval(tick);
	}, [reduced]);

	const verb = verbs[index % Math.max(verbs.length, 1)];
	const started = Date.parse(since);
	const elapsed = Number.isNaN(started) ? null : formatElapsed((now - started) / 1000);
	if (reduced || verb === undefined) {
		return <span className={className}>{fallback}</span>;
	}
	return (
		<span className={className}>
			{before}
			<span
				data-testid="working-verb"
				className={cx(
					"font-medium text-ink transition-opacity duration-[var(--duration-base)]",
					visible ? "opacity-100" : "opacity-0",
				)}
			>
				{verb}
			</span>
			{after}
			{elapsed !== null && <span className="text-ink-muted">{elapsed}</span>}
		</span>
	);
}
