import { translate } from "@/core/i18n/translate";
import { cx } from "@/shared/lib/cx";
import { SettingsCard } from "@/shared/ui/settings-card";
import { useThemePicker } from "../use-cases/use-theme-picker.use-case";

/** Choose how the app looks on this browser: follow the system, or light, dark or high contrast. */
export function ThemePickerView() {
	const { viewModel, handlers } = useThemePicker();
	return (
		<SettingsCard title={translate("theme.title")}>
			<div role="radiogroup" aria-label={translate("theme.title")} className="flex flex-wrap gap-1">
				{viewModel.options.map((option) => (
					// biome-ignore lint/a11y/useSemanticElements: a segmented control, with the radio group role and keyboard of a native one on the buttons
					<button
						key={option.preference}
						type="button"
						role="radio"
						aria-checked={option.selected}
						onClick={() => handlers.onSelect(option.preference)}
						className={cx(
							"rounded-control px-3 py-1.5 text-sm outline-focus focus-visible:outline-2 max-md:min-h-11",
							option.selected
								? "bg-selected font-medium text-ink"
								: "text-ink-muted hover:bg-hover hover:text-ink",
						)}
					>
						{option.label}
					</button>
				))}
			</div>
		</SettingsCard>
	);
}
