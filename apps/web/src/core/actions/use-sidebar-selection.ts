import { useEffect } from "react";
import { useInjected } from "../di/use-injected";
import { useSelectionRepository } from "../repositories/use-selection.repository";
import { ActionServiceToken } from "../services/action.service";
import { SelectionServiceToken } from "../services/selection.service";
import { ViewScopeServiceToken } from "../services/view-scope.service";
import { toSidebarContext } from "./sidebar-context";

/** One row of the sidebar as the keyboard selection sees it. */
export interface SidebarRow {
	readonly id: string;
	readonly openPath?: string | undefined;
	readonly itemContexts?: readonly string[] | undefined;
	readonly itemData?: Readonly<Record<string, string>> | undefined;
}

/**
 * Keyboard selection for the sidebar's rows (#553): `j`/`k` move through them, `↵` opens one, and a row's own actions
 * (a channel's `→`/`←`) apply to it, but only while focus is in the sidebar: the selection follows focus and ends when
 * focus leaves, so the page's own lists keep their keys. A use case passes the rows in the order shown (a channel and,
 * below it, its unfolded threads) and spreads `handlers`; the view hands `selectedId` to each `Selectable`.
 */
export function useSidebarSelection(scope: string, rows: readonly SidebarRow[]) {
	const actions = useInjected(ActionServiceToken);
	const selection = useInjected(SelectionServiceToken);
	const scopes = useInjected(ViewScopeServiceToken);
	const ids = rows.map((row) => row.id);
	const storedId = useSelectionRepository(scope);
	const selected = rows.find((row) => row.id === storedId) ?? null;
	const orderKey = ids.join(",");
	const itemKey = JSON.stringify([selected?.openPath, selected?.itemContexts, selected?.itemData]);

	// biome-ignore lint/correctness/useExhaustiveDependencies: the rows' order and the selected row are the inputs
	useEffect(() => {
		if (storedId === null) {
			return;
		}
		const context = toSidebarContext({
			scope,
			ids,
			selectedId: selected?.id ?? null,
			openPath: selected?.openPath,
			itemContexts: selected?.itemContexts ?? [],
			itemData: selected?.itemData ?? {},
		});
		void actions.publish(scope, context.contexts, context.data);
	}, [actions, scope, orderKey, storedId, selected?.id, itemKey]);

	return {
		selectedId: selected?.id ?? null,
		handlers: {
			onSelect: (id: string) => void selection.changeSelection(scope, "set", ids, id),
			/** Focus left the sidebar: the selection and what it published end. */
			onLeave: () => void scopes.end(scope),
		},
	};
}
