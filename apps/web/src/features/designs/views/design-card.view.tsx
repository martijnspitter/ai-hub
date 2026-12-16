import { translate } from "@/core/i18n/translate";
import type { DesignCardEntry } from "../types/design.types";
import { useDesignCard } from "../use-cases/use-design-card.use-case";
import { DesignTileView } from "./design-tile.view";

/**
 * The `design@1` card (ADR-0039, #786): one live preview per variant, one to three, as a message carries them. The
 * previews are inert and run only while on screen; opening one shows it full size in the app (`/designs/:id`).
 */
export function DesignCardView({ entries }: { entries: readonly DesignCardEntry[] }) {
	const { viewModel } = useDesignCard(entries);
	if (!viewModel.available) {
		return null;
	}
	return (
		<section
			data-card="design@1"
			aria-label={translate("card.design")}
			className="grid grid-cols-[repeat(auto-fill,minmax(min(100%,15rem),21rem))] gap-3"
		>
			{entries.map((entry) => (
				<DesignTileView key={entry.id} entry={entry} siblings={viewModel.siblings} />
			))}
		</section>
	);
}
