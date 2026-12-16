// English copy of the designs feature (#786, ADR-0039). Merged into the app bundle in app/i18n.ts.
export const en = {
	"actions.design.widthPhone": "Show the design at phone width",
	"actions.design.widthTablet": "Show the design at tablet width",
	"actions.design.widthDesktop": "Show the design at full width",
	"actions.design.compare": "Compare two versions side by side",
	"actions.design.previousVariant": "Show the previous variant",
	"actions.design.nextVariant": "Show the next variant",
	"actions.design.olderVersion": "Show the older version",
	"actions.design.newerVersion": "Show the newer version",
	"actions.design.back": "Back to the thread",

	"card.design": "Designs",
	"designs.frame.escaped": "This design tried to open another page and was stopped",
	"designs.tile.open": "Open {name} full size",
	"designs.tile.preview": "Preview of {name}",
	"designs.tile.loading": "Loading the design…",
	"designs.tile.withdrawn": "Withdrawn",
	"designs.tile.withdrawnHint": "Its author took this design back.",

	"designs.failed.notFound":
		"This design isn't there, or it belongs to a thread you can't see. Open it from the message that carries it.",
	"designs.failed.contentMissing":
		"This design's content is gone from the hub. Ask its author to send it again.",
	"designs.failed.other": "Couldn't load this design.",

	"designs.viewer.label": "Design",
	"designs.viewer.back": "Back to the thread",
	"designs.viewer.backHint": "Back to the thread · {keys}",
	"designs.viewer.notice":
		"Made by an agent, and for looking: don't type real data, passwords or keys into it.",
	"designs.viewer.meta": "Posted by {author} · {time}",
	"designs.viewer.loading": "Loading the design…",
	"designs.viewer.withdrawn": "This design was withdrawn by its author.",
	"designs.viewer.widths": "Preview width",
	"designs.viewer.variants": "Variants",
	"designs.viewer.versions": "Versions",
	"designs.viewer.compare": "Compare",
	"designs.viewer.compareHint": "Compare two versions side by side · {keys}",
	"designs.viewer.compareNone": "Compare needs a second version",
	"designs.viewer.frames": "Designs",

	"designs.width.phone": "Phone",
	"designs.width.tablet": "Tablet",
	"designs.width.desktop": "Desktop",
	"designs.width.full": "full width",
	"designs.width.hint": "{name} · {size} · {keys}",
	"designs.version": "Version {number}",
	"designs.versionOf": "Version {number} of {count}",
} as const;
