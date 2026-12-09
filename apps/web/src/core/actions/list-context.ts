import type { ActionContext } from "./action";

/** What a list publishes so the list actions (`list.next`, `list.open`…) know which list they move and where. */
export interface ListContextInput {
	/** The view scope that owns the list's selection. */
	readonly scope: string;
	/** The items in the order they are shown. */
	readonly ids: readonly string[];
	readonly selectedId: string | null;
	/** Where `enter` goes for the selected item, when it opens something. */
	readonly openPath?: string | undefined;
	/** Where `space` goes for the selected item: the page with its details in the side panel (`?panel=`). */
	readonly previewPath?: string | undefined;
	/** The contexts of the selected item's own actions (`inbox-item`), published only while there is a selection. */
	readonly itemContexts?: readonly string[];
	/** The values the selected item's own actions need. */
	readonly itemData?: Readonly<Record<string, string>>;
}

/** The context of a list view: `list` always, the item's own contexts and values while an item is selected. */
export function toListContext(input: ListContextInput): ActionContext {
	const selected = input.selectedId !== null && input.ids.includes(input.selectedId);
	return {
		contexts: [
			"list",
			// `space` previews only where the row has a side panel; elsewhere it is free for the row's own actions (#621).
			...(selected && input.previewPath ? ["list-preview"] : []),
			...(selected ? (input.itemContexts ?? []) : []),
		],
		data: {
			listScope: input.scope,
			listIds: input.ids.join(","),
			...(selected && input.selectedId !== null ? { selectedId: input.selectedId } : {}),
			...(selected && input.openPath ? { openPath: input.openPath } : {}),
			...(selected && input.previewPath ? { previewPath: input.previewPath } : {}),
			...(selected ? input.itemData : {}),
		},
	};
}
