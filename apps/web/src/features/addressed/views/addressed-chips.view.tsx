import { translate } from "@/core/i18n/translate";
import { RemovableChip } from "@/shared/ui/removable-chip";
import type { AddressedViewModel } from "../types/addressed.types";

/**
 * The chips above a composer's input (#833): who the messages written here are for ("For Anna's agent"), each one
 * removable. Nothing while the messages are for the person only.
 */
export function AddressedChipsView({
	viewModel,
	onRemove,
}: {
	viewModel: AddressedViewModel;
	onRemove: (handle: string) => void;
}) {
	if (viewModel.chips.length === 0) {
		return null;
	}
	return (
		<ul aria-label={translate("addressed.list")} className="flex basis-full flex-wrap gap-1.5">
			{viewModel.chips.map((chip) => (
				<li key={chip.handle}>
					<RemovableChip
						label={chip.label}
						removeLabel={chip.removeLabel}
						onRemove={() => onRemove(chip.handle)}
					/>
				</li>
			))}
		</ul>
	);
}
