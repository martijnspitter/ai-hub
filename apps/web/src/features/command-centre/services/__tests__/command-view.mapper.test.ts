import { describe, expect, it } from "vitest";
import {
	type CommandViewDefinition,
	type CommandViewItem,
	defineCommandView,
} from "@/core/actions/command-view";
import { translate } from "@/core/i18n/translate";
import {
	filterLocalItems,
	highlightedItem,
	itemActions,
	toActionEntries,
	toNotice,
	toViewItems,
} from "../command-view.mapper";

const open = {
	actionId: "nav.open",
	data: { path: "/a" },
	label: "actions.search.openResult",
} as const;
const item = (id: string, label: string, extra: Partial<CommandViewItem["actions"]> = {}) =>
	({
		id,
		label,
		hint: `${label} hint`,
		actions: { primary: open, ...extra },
	}) satisfies CommandViewItem;

const view = (source: "local" | "remote"): CommandViewDefinition =>
	defineCommandView({
		id: "demo",
		title: "commandCentre.view.search",
		placeholder: "search.placeholder",
		source,
		states: {
			idle: { title: "search.idle", help: ["search.help.in"] },
			empty: "search.empty",
			loading: "search.loading",
			failed: "search.failed",
		},
		useItems: () => ({ state: "ready", items: [] }),
	});

describe("filterLocalItems", () => {
	const items = [item("a", "Harbour"), item("b", "Lantern"), item("c", "Meadow")];

	it("keeps everything while nothing is typed", () => {
		expect(filterLocalItems(items, "  ")).toEqual(items);
	});

	it("keeps the items that fuzzy-match the label or the hint, best first", () => {
		expect(filterLocalItems(items, "lan").map((entry) => entry.id)).toEqual(["b"]);
		expect(filterLocalItems(items, "zzz")).toEqual([]);
	});
});

describe("toViewItems", () => {
	const items = [item("a", "Harbour"), item("b", "Lantern")];
	const data = { state: "ready", items } as const;

	it("filters a local view, and lists a remote view's answer as it is", () => {
		expect(toViewItems(view("local"), data, "lan").map((entry) => entry.id)).toEqual(["b"]);
		expect(toViewItems(view("remote"), data, "lan").map((entry) => entry.id)).toEqual(["a", "b"]);
	});
});

describe("highlightedItem", () => {
	const items = [item("a", "A"), item("b", "B")];

	it("is the highlighted item, the first before the list says, and none for an empty list", () => {
		expect(highlightedItem(items, "b")?.id).toBe("b");
		expect(highlightedItem(items, null)?.id).toBe("a");
		expect(highlightedItem(items, "gone")?.id).toBe("a");
		expect(highlightedItem([], null)).toBeNull();
	});
});

describe("itemActions and toActionEntries", () => {
	const secondary = { ...open, label: "actions.search.openResultInPanel" } as const;
	const more = { ...open, label: "actions.search.copyLink" } as const;

	it("lists the primary, the secondary, then the others", () => {
		const full = item("a", "A", { secondary, more: [more] });
		expect(itemActions(full)).toEqual([open, secondary, more]);
		expect(itemActions(item("a", "A"))).toEqual([open]);
	});

	it("gives ↵ to the primary and ⌘↵ to the secondary", () => {
		const entries = toActionEntries(item("a", "A", { secondary, more: [more] }), true);
		expect(entries.map((entry) => entry.keys)).toEqual([["Enter"], ["⌘Enter"], []]);
		expect(entries.map((entry) => entry.index)).toEqual([0, 1, 2]);
		// Without a secondary action the second entry has no keys.
		expect(toActionEntries(item("a", "A", { more: [more] }), true).map((e) => e.keys)).toEqual([
			["Enter"],
			[],
		]);
	});
});

describe("toNotice", () => {
	const definition = view("remote");

	it("says what the view has to say instead of rows, and nothing while it lists some", () => {
		expect(toNotice(definition, "idle", 0, "")).toMatchObject({
			kind: "idle",
			help: [translate("search.help.in")],
		});
		expect(toNotice(definition, "loading", 0, "x")).toMatchObject({ kind: "loading" });
		expect(toNotice(definition, "failed", 0, "x")).toMatchObject({ kind: "failed", role: "alert" });
		expect(toNotice(definition, "ready", 0, " x ")).toMatchObject({
			kind: "empty",
			title: translate("search.empty", { query: "x" }),
		});
		expect(toNotice(definition, "ready", 2, "x")).toBeNull();
	});

	it("an idle view without help text lists nothing and says nothing", () => {
		const bare = defineCommandView({ ...definition, states: { ...definition.states } });
		const { idle: _idle, ...states } = bare.states;
		expect(toNotice({ ...bare, states }, "idle", 0, "")).toMatchObject({ kind: "empty" });
	});
});
