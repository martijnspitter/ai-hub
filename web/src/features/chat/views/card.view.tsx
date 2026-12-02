import { translate } from "@/core/i18n/translate";
import { FactsCard } from "@/shared/ui/facts-card";
import type { CardViewModel } from "../use-cases/card.view-model";

/** A message's card, drawn by the design-system component for its type@version (ADR-0026). */
export function CardView({ card }: { card: CardViewModel }) {
	switch (card.kind) {
		case "facts@1":
			return <FactsCard aria-label={translate("card.facts")} title={card.title} rows={card.rows} />;
	}
}
