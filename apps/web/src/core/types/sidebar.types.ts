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

/** The dialog behind the sidebar's "+" (browse, join or create a channel). A person to talk to is the `chat.direct` view. */
export type PickerId = "channels";
