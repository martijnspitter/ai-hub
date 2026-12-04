import { cx } from "../lib/cx";

export interface KeyCapsProps {
	/** One entry per chord, already formatted (`["G", "I"]`, `["Ctrl K"]`). */
	readonly keys: readonly string[];
	readonly className?: string;
}

/** The keys of a keybinding as key caps. */
export function KeyCaps({ keys, className }: KeyCapsProps) {
	return (
		<span className={cx("inline-flex shrink-0 items-center gap-1", className)}>
			{keys.map((key, index) => (
				<kbd
					// biome-ignore lint/suspicious/noArrayIndexKey: a chord can repeat in a sequence, the order is the identity
					key={index}
					className="inline-flex min-w-5 items-center justify-center rounded-control border border-line bg-surface-sunken px-1.5 py-0.5 font-mono text-ink-muted text-xs"
				>
					{key}
				</kbd>
			))}
		</span>
	);
}
