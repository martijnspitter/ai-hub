import type { ActionContext } from "./action";

/** What the sidebar publishes while one of its rows has focus, so `j`/`k`/`↵` and the row's own actions know where. */
export interface SidebarContextInput {
	/** The view scope that owns the sidebar's selection. */
	readonly scope: string;
	/** The rows in the order shown (channels, with their unfolded threads below them). */
	readonly ids: readonly string[];
	readonly selectedId: string | null;
	/** Where `↵` goes for the selected row. */
	readonly openPath?: string | undefined;
	/** The contexts of the selected row's own actions (a channel row: `channel`), published only while it is selected. */
	readonly itemContexts?: readonly string[];
	/** The values those actions need. */
	readonly itemData?: Readonly<Record<string, string>>;
}

/** The context of a sidebar with a focused row: `sidebar-row` and the row's own; nothing without a selected row. */
export function toSidebarContext(input: SidebarContextInput): ActionContext {
	const selected = input.selectedId !== null && input.ids.includes(input.selectedId);
	if (!selected || input.selectedId === null) {
		return { contexts: [], data: {} };
	}
	return {
		contexts: ["sidebar-row", ...(input.itemContexts ?? [])],
		data: {
			sidebarScope: input.scope,
			sidebarIds: input.ids.join(","),
			selectedId: input.selectedId,
			...(input.openPath ? { openPath: input.openPath } : {}),
			...input.itemData,
		},
	};
}
