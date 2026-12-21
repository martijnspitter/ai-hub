import { translate } from "@/core/i18n/translate";
import { Button } from "@/shared/ui/button";
import { Icon } from "@/shared/ui/icon";
import { Menu } from "@/shared/ui/menu";
import type {
	ComparisonPickerViewModel,
	DiffComparisonHandlers,
} from "../types/diff-comparison.types";

/**
 * "Compare with": the versions before the one on screen (#849), beside the version switcher. A version with no commit
 * (a worktree diff) is there but disabled, and says so. On a phone the list is a sheet from the bottom.
 */
export function DiffComparisonPickerView({
	picker,
	handlers,
}: {
	picker: ComparisonPickerViewModel;
	handlers: Pick<DiffComparisonHandlers, "onOpenPicker" | "onCompare">;
}) {
	return (
		<Menu
			aria-label={translate("diffComparisons.picker")}
			open={picker.open}
			onOpenChange={handlers.onOpenPicker}
			sheet={
				picker.sheet
					? {
							title: translate("diffComparisons.compareWith"),
							closeLabel: translate("diffComparisons.picker.close"),
						}
					: undefined
			}
			trigger={
				<Button
					data-diff-compare
					disabled={picker.pending}
					aria-busy={picker.pending}
					className="min-h-7 gap-1 px-2 py-0 text-xs max-md:min-h-11"
				>
					{picker.label}
					<Icon name="chevrons" className="size-3.5" />
				</Button>
			}
			items={picker.options.map((option) => ({
				id: option.id,
				label: option.label,
				disabled: option.disabled,
				onSelect: () => handlers.onCompare(option.id),
			}))}
		/>
	);
}
