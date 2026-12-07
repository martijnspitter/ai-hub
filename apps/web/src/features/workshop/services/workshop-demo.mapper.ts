import type {
	CommandItemAction,
	CommandViewData,
	CommandViewItem,
} from "@/core/actions/command-view";
import { translate } from "@/core/i18n/translate";
import { fuzzyScore } from "@/shared/lib/fuzzy";

/** The sample things the workshop's command views list. */
const sampleKeys = ["harbour", "lantern", "meadow", "compass", "orchard", "quartz"] as const;

const copy: CommandItemAction = {
	actionId: "code.copy",
	data: { text: "workshop" },
	label: "workshop.commandView.copy",
	stays: true,
};

/** A sample item: opens nothing (the workshop is a gallery), so its actions copy the word. */
function sampleItem(key: (typeof sampleKeys)[number]): CommandViewItem {
	const label = translate(`workshop.commandView.item.${key}`);
	const action = { ...copy, data: { text: label } };
	return {
		id: key,
		label,
		hint: translate(`workshop.commandView.hint.${key}`),
		actions: { primary: action, secondary: action, more: [action] },
		detail: { key },
	};
}

export const sampleItems = (): CommandViewItem[] => sampleKeys.map(sampleItem);

/** The local view: every sample item (the command centre filters them as the person types). */
export function toLocalDemoData(): CommandViewData {
	return { state: "ready", items: sampleItems() };
}

/** What the demo's "server" has for the typed text. */
export function serverMatches(query: string): CommandViewItem[] {
	return sampleItems().filter((item) => fuzzyScore(query, item.label) !== null);
}

/** The server view: nothing typed is idle, the answer is on its way until the demo request is done. */
export function toServerDemoData(
	query: string,
	status: "pending" | "done" | "failed" | null,
	accessory: string,
): CommandViewData {
	const options = [
		{ id: "all", label: translate("workshop.commandView.option.all") },
		{ id: "failing", label: translate("workshop.commandView.option.failing") },
	];
	if (query.trim() === "") {
		return { state: "idle", items: [], options };
	}
	if (accessory === "failing" && status === "done") {
		return { state: "failed", items: [], options };
	}
	if (status === "done") {
		return { state: "ready", items: serverMatches(query), options };
	}
	return { state: status === "failed" ? "failed" : "loading", items: [], options };
}
