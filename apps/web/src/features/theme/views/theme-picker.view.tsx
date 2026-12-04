import { translate } from "@/core/i18n/translate";
import { cx } from "@/shared/lib/cx";
import { useThemePicker } from "../use-cases/use-theme-picker.use-case";

/** Choose how the app looks on this browser: follow the system, or light, dark or high contrast. */
export function ThemePickerView() {
	const { viewModel, handlers } = useThemePicker();
	return (
		<section aria-labelledby="theme-title" className="flex flex-col gap-1.5">
			<h2 id="theme-title" className="font-medium text-xs text-ink-muted">
				{translate("theme.title")}
			</h2>
			<div role="radiogroup" aria-labelledby="theme-title" className="flex flex-wrap gap-1">
				{viewModel.options.map((option) => (
					// biome-ignore lint/a11y/useSemanticElements: a segmented control, with the radio group role and keyboard of a native one on the buttons
					<button
						key={option.preference}
						type="button"
						role="radio"
						aria-checked={option.selected}
						onClick={() => handlers.onSelect(option.preference)}
						className={cx(
							"rounded-control px-2 py-0.5 text-xs outline-focus focus-visible:outline-2",
							option.selected
								? "bg-selected font-medium text-ink"
								: "text-ink-muted hover:bg-hover hover:text-ink",
						)}
					>
						{option.label}
					</button>
				))}
			</div>
		</section>
	);
}
