// English copy of the workshop's specimens of designs (#786). Merged into the app bundle in app/i18n.ts.
export const en = {
	"designs.specimens.title": "Designs",
	"designs.specimens.description":
		"Artifacts of kind design (#786, ADR-0039): the design@1 card's live previews and the full-size view. Every design is drawn in a sandboxed frame; the previews are inert and scaled into the card. Sample designs; the controls do nothing.",
	"designs.specimens.card": "The design card",
	"designs.specimens.card.description":
		"One live preview per variant, with its name and rationale. A click on a tile opens it full size.",
	"designs.specimens.states": "A tile in each state",
	"designs.specimens.loading": "Reading the design",
	"designs.specimens.failed": "Couldn't read it",
	"designs.specimens.withdrawn": "Withdrawn: no frame",
	"designs.specimens.states.description":
		"A design that is still being read, one that couldn't be read, and one its author withdrew (its content is gone; the card says so).",
	"designs.specimens.viewer": "The full-size view",
	"designs.specimens.viewer.description":
		"Width presets, the card's variants, the versions of a design, and two versions side by side. On a phone it is the whole screen without the presets.",
	"designs.specimens.desktop": "Full width, with three variants",
	"designs.specimens.phone": "Phone width",
	"designs.specimens.compare": "Two versions side by side, at tablet width",
	"designs.specimens.viewerWithdrawn": "A withdrawn design",
} as const;
