/** What the sidebar remembers about this browser. */
export interface SidebarPrefs {
	/** Space ids (`spc_…`) the person starred. */
	readonly starred: readonly string[];
	/** Sections the person folded (`SidebarSection`). */
	readonly folded: readonly string[];
}

/** The sidebar's sections that fold. */
export const sidebarSections = ["swarms", "direct", "channels"] as const;
export type SidebarSection = (typeof sidebarSections)[number];

/** The dialogs behind the sidebar's "New" (a person to talk to) and "+" (browse, join or create a channel). */
export type PickerId = "direct" | "channels";
