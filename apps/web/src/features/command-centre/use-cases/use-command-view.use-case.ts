import { useEffect, useId } from "react";
import type { CommandItemAction, CommandViewDefinition } from "@/core/actions/command-view";
import { useInjected } from "@/core/di/use-injected";
import { translate } from "@/core/i18n/translate";
import { useLayoutRepository } from "@/core/repositories/use-layout.repository";
import { ActionServiceToken } from "@/core/services/action.service";
import { ViewScopeServiceToken } from "@/core/services/view-scope.service";
import { formatBinding } from "@/shared/lib/chord";
import { isMacPlatform } from "@/shared/lib/platform";
import { useCommandCentreRepository } from "../repositories/use-command-centre.repository";
import { CommandCentreServiceToken } from "../services/command-centre.service";
import {
	highlightedItem,
	itemActions,
	toActionEntries,
	toNotice,
	toRowViewModel,
	toViewItems,
} from "../services/command-view.mapper";

/**
 * A view of the command centre (#403): its own search bar, accessory dropdown and chips, the rows its source answers for the
 * typed text (a local view's are filtered here), a detail pane for the highlighted row on a screen wide enough, and the
 * action panel (`⌘K`). Running anything is the item's action, run like a button's click.
 */
export function useCommandView(definition: CommandViewDefinition) {
	const service = useInjected(CommandCentreServiceToken);
	const actions = useInjected(ActionServiceToken);
	const scopes = useInjected(ViewScopeServiceToken);
	const scope = useId();
	const { stack, query, highlighted, actionsOpen } = useCommandCentreRepository();
	const narrow = useLayoutRepository().narrow;
	const accessory = stack.at(-1)?.accessory ?? definition.accessory?.defaultOption ?? "";
	const data = definition.useItems({ query, accessory });
	const items = toViewItems(definition, data, query);
	const current = highlightedItem(items, highlighted);
	const mac = isMacPlatform();

	// While a view is open `⌘K` shows its item's actions: this tells the action system a view is on screen.
	useEffect(() => {
		void actions.publish(scope, ["command-view"]);
		return () => void scopes.end(scope);
	}, [actions, scopes, scope]);

	const runAction = (index: number) => {
		const action: CommandItemAction | undefined = current ? itemActions(current)[index] : undefined;
		return action ? service.runItem(action) : undefined;
	};
	const runItem = (id: string) => {
		const item = items.find((candidate) => candidate.id === id);
		return item ? service.runItem(item.actions.primary) : undefined;
	};

	return {
		viewModel: {
			breadcrumb: translate(definition.title),
			placeholder: translate(definition.placeholder),
			query,
			chips: data.chips ?? [],
			accessory: definition.accessory
				? {
						label: translate(definition.accessory.label),
						value: accessory,
						options: (data.options ?? []).map((option) => ({
							value: option.id,
							label: option.label,
						})),
					}
				: null,
			rows: items.map(toRowViewModel),
			notice: toNotice(definition, data.state, items.length, query),
			highlightedId: current?.id ?? null,
			detail: !narrow && definition.Detail && current ? { item: current } : null,
			actionEntries: current ? toActionEntries(current, mac) : [],
			actionsOpen: actionsOpen && current !== null,
			keys: {
				run: formatBinding("enter", mac),
				secondary: current?.actions.secondary ? formatBinding("mod+enter", mac) : [],
				actions: formatBinding("mod+k", mac),
			},
		},
		handlers: {
			onQueryChange: (value: string) => void service.change({ query: value }),
			onAccessoryChange: (value: string) => void service.change({ accessory: value }),
			onHighlight: (id: string | null) => void service.change({ highlighted: id }),
			onRun: (id: string) => void runItem(id),
			onRunSecondary: () => void runAction(1),
			onRunAction: (index: number) => void runAction(index),
			onActionsOpenChange: (open: boolean) => void service.change({ actions: open }),
			onBack: () => void service.change({ back: true }),
		},
	};
}
