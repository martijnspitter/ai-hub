// Public surface of the designs feature (#786, ADR-0039): the `design@1` card (the cards feature draws it through
// `DesignCardView`, parsing its data with `toDesignEntries`), the full-size view the router mounts, and the specimens'
// pure views for the workshop.

export { designSamples } from "./adapters/design-samples";
export { designSampleUrl } from "./adapters/in-memory-designs.adapter";
export { designsFeature } from "./designs.feature";
export { toDesignEntries } from "./services/design-card.mapper";
export { toDesignViewerViewModel } from "./services/design-viewer.mapper";
export type {
	Artifact,
	DesignCardEntry,
	DesignTileViewModel,
	DesignViewerHandlers,
	DesignViewerViewModel,
} from "./types/design.types";
export { DesignCardView } from "./views/design-card.view";
export { DesignTileBodyView } from "./views/design-tile.view";
export { DesignViewerBodyView, DesignViewerView } from "./views/design-viewer.view";
