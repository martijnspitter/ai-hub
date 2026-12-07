import type {
	CommandItemAction,
	CommandViewData,
	CommandViewDefinition,
	CommandViewItem,
} from "@/core/actions/command-view";
import { translate } from "@/core/i18n/translate";
import { formatBinding } from "@/shared/lib/chord";
import { fuzzyScore } from "@/shared/lib/fuzzy";
import type {
	CommandViewActionViewModel,
	CommandViewNoticeViewModel,
	CommandViewRowViewModel,
} from "../types/command-centre.types";

/** A local view's items that fuzzy-match the typed text, best first; everything while nothing is typed. */
export function filterLocalItems(
	items: readonly CommandViewItem[],
	query: string,
): readonly CommandViewItem[] {
	if (query.trim() === "") {
		return items;
	}
	return items
		.map((item) => {
			const byLabel = fuzzyScore(query, item.label);
			const byHint = fuzzyScore(query, item.hint ?? "");
			return byLabel === null && byHint === null
				? null
				: { item, score: Math.max(byLabel ?? Number.NEGATIVE_INFINITY, (byHint ?? -1e9) - 3) };
		})
		.filter((entry): entry is { item: CommandViewItem; score: number } => entry !== null)
		.sort((a, b) => b.score - a.score)
		.map((entry) => entry.item);
}

/** The rows a view lists: its own items as they are (a remote view) or filtered by the command centre (a local one). */
export function toViewItems(
	definition: CommandViewDefinition,
	data: CommandViewData,
	query: string,
): readonly CommandViewItem[] {
	return definition.source === "local" ? filterLocalItems(data.items, query) : data.items;
}

export const toRowViewModel = (item: CommandViewItem): CommandViewRowViewModel => ({
	id: item.id,
	label: item.label,
	hint: item.hint ?? "",
});

/** The highlighted item, or the first while the list has not said which it highlights yet. */
export function highlightedItem(
	items: readonly CommandViewItem[],
	highlighted: string | null,
): CommandViewItem | null {
	return items.find((item) => item.id === highlighted) ?? items[0] ?? null;
}

/** Every action an item offers in the order `[primary, secondary, ...more]`. */
export function itemActions(item: CommandViewItem): readonly CommandItemAction[] {
	const { primary, secondary, more } = item.actions;
	return [primary, ...(secondary ? [secondary] : []), ...(more ?? [])];
}

/** The action panel: `↵` for the primary action, `⌘↵` for the secondary one, the others without keys. */
export function toActionEntries(item: CommandViewItem, mac: boolean): CommandViewActionViewModel[] {
	return itemActions(item).map((action, index) => ({
		index,
		label: translate(action.label),
		keys:
			index === 0
				? formatBinding("enter", mac)
				: index === 1 && item.actions.secondary
					? formatBinding("mod+enter", mac)
					: [],
	}));
}

/** What the view says instead of rows, or null while it lists some. */
export function toNotice(
	definition: CommandViewDefinition,
	state: CommandViewData["state"],
	itemCount: number,
	query: string,
): CommandViewNoticeViewModel | null {
	const { states } = definition;
	const typed = query.trim();
	if (state === "idle" && states.idle) {
		return {
			kind: "idle",
			role: "status",
			title: translate(states.idle.title),
			help: states.idle.help.map((key) => translate(key)),
		};
	}
	if (state === "loading") {
		return { kind: "loading", role: "status", title: translate(states.loading), help: [] };
	}
	if (state === "failed") {
		return { kind: "failed", role: "alert", title: translate(states.failed), help: [] };
	}
	if (itemCount === 0) {
		return {
			kind: "empty",
			role: "status",
			title: translate(states.empty, { query: typed }),
			help: [],
		};
	}
	return null;
}
