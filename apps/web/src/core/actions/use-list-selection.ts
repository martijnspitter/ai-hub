import { useEffect } from "react";
import { useInjected } from "../di/use-injected";
import { useSelectionRepository } from "../repositories/use-selection.repository";
import { ActionServiceToken } from "../services/action.service";
import { SelectionServiceToken } from "../services/selection.service";
import { toListContext } from "./list-context";

/** One row of a list as the selection model sees it. */
export interface ListRow {
	readonly id: string;
	/** Where `enter` goes. */
	readonly openPath?: string | undefined;
	/** Where `space` goes: the page with this row's details in the side panel. */
	readonly previewPath?: string | undefined;
	/** The contexts of the row's own actions (`inbox-item`), and the values they need. */
	readonly itemContexts?: readonly string[] | undefined;
	readonly itemData?: Readonly<Record<string, string>> | undefined;
}

/**
 * The one way a list gets keyboard selection (#222): the selected row of the list the view scope `scope` owns, and
 * the list published to the action system so `j`/`k`/`g g`/`G`/`enter` and the selected row's own actions work. A use
 * case passes its rows in the order shown and spreads `handlers` (focus or a click inside a row selects it) into its
 * own; the view hands `selectedId` to each `Selectable`. Several sections are one list: pass all their rows.
 */
export function useListSelection(scope: string, rows: readonly ListRow[]) {
	const actions = useInjected(ActionServiceToken);
	const selection = useInjected(SelectionServiceToken);
	const ids = rows.map((row) => row.id);
	const selectedId = useSelectionRepository(scope);
	const selected = rows.find((row) => row.id === selectedId) ?? null;
	const orderKey = ids.join(",");
	const itemKey = JSON.stringify([
		selected?.openPath,
		selected?.previewPath,
		selected?.itemContexts,
		selected?.itemData,
	]);

	// biome-ignore lint/correctness/useExhaustiveDependencies: the rows' order and the selected row are the inputs
	useEffect(() => {
		const context = toListContext({
			scope,
			ids,
			selectedId: selected?.id ?? null,
			openPath: selected?.openPath,
			previewPath: selected?.previewPath,
			itemContexts: selected?.itemContexts ?? [],
			itemData: selected?.itemData ?? {},
		});
		void actions.publish(scope, context.contexts, context.data);
	}, [actions, scope, orderKey, selected?.id, itemKey]);

	return {
		selectedId: selected?.id ?? null,
		handlers: {
			onSelect: (id: string) => void selection.changeSelection(scope, "set", ids, id),
		},
	};
}
