import { cx } from "@/shared/lib/cx";

export interface SuggestionViewModel {
	readonly id: string;
	readonly trigger: string;
	readonly handle: string;
	readonly label: string;
	readonly active: boolean;
}

/** The autocomplete list under an input: people and agents after an @, commands after a /. */
export function SuggestionsView({
	id,
	label,
	suggestions,
	onPick,
}: {
	id: string;
	label: string;
	suggestions: readonly SuggestionViewModel[];
	onPick: (handle: string) => void;
}) {
	if (suggestions.length === 0) {
		return null;
	}
	return (
		<div
			id={id}
			role="listbox"
			aria-label={label}
			className="absolute bottom-full left-0 z-10 mb-1 flex w-72 flex-col rounded-panel border border-line bg-surface p-1 shadow-panel"
		>
			{suggestions.map((suggestion) => (
				<div
					key={suggestion.id}
					id={suggestion.id}
					role="option"
					tabIndex={-1}
					aria-selected={suggestion.active}
					className={cx(
						"flex cursor-pointer items-baseline justify-between gap-2 rounded-control px-2 py-1 text-sm",
						suggestion.active ? "bg-selected" : "hover:bg-hover",
					)}
					onMouseDown={(event) => {
						event.preventDefault();
						onPick(suggestion.handle);
					}}
				>
					<span className="font-medium">{`${suggestion.trigger}${suggestion.handle}`}</span>
					<span className="truncate text-ink-muted text-xs">{suggestion.label}</span>
				</div>
			))}
		</div>
	);
}
