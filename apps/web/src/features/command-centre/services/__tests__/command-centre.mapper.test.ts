import { describe, expect, it } from "vitest";
import { defineAction } from "@/core/actions/action";
import type { ActionGroup, ActionPlace } from "@/core/actions/action-groups";
import { NavigateCommand } from "@/core/commands/navigate.command";
import { translate } from "@/core/i18n/translate";
import type { CatalogCommand } from "@/features/extensions";
import type { Place } from "../../types/command-centre.types";
import { toCommandCentreGroups } from "../command-centre.mapper";

const go = (
	id: string,
	label: "nav.inbox" | "nav.work" | "nav.sessions",
	where = "global",
	group: ActionGroup = "navigation",
) => defineAction({ id, group, label, where, command: () => NavigateCommand({ path: "/" }) });

const inbox = go("nav.inbox", "nav.inbox");
const work = go("nav.work", "nav.work", "global", "app");
const agent = go("nav.sessions", "nav.sessions", "thread", "thread");

const places: Place[] = [
	{
		id: "place:/channels/dev",
		kind: "channel",
		label: "#dev",
		hint: "Everything",
		path: "/channels/dev",
	},
	{
		id: "place:/agents/agt_1",
		kind: "agent",
		label: "Anna's agent",
		hint: "@anna/agent",
		path: "/agents/agt_1",
	},
];

const base = {
	actions: [inbox, work, agent],
	sequenceOf: (id: string) => (id === "nav.inbox" ? ["g", "i"] : null),
	places,
	recents: [] as string[],
	query: "",
	mac: false,
};

const ids = (groups: ReturnType<typeof toCommandCentreGroups>) =>
	groups.map((g) => [g.value, g.items.map((i) => i.id)]);

describe("toCommandCentreGroups without a search", () => {
	it("lists the groups in their fixed order, then some places, when no page published a place", () => {
		expect(ids(toCommandCentreGroups(base))).toEqual([
			["navigation", ["action:nav.inbox"]],
			["thread", ["action:nav.sessions"]],
			["app", ["action:nav.work"]],
			["places", ["place:/channels/dev", "place:/agents/agt_1"]],
		]);
	});

	it("labels each group from the action groups", () => {
		expect(toCommandCentreGroups(base).map((g) => g.label)).toEqual([
			translate("actionGroup.navigation"),
			translate("actionGroup.thread"),
			translate("actionGroup.app"),
			translate("commandCentre.group.places"),
		]);
	});

	it("puts recent items first, once", () => {
		const groups = toCommandCentreGroups({
			...base,
			recents: ["place:/channels/dev", "action:nav.work", "action:gone"],
		});
		expect(ids(groups)).toEqual([
			["recent", ["place:/channels/dev", "action:nav.work"]],
			["navigation", ["action:nav.inbox"]],
			["thread", ["action:nav.sessions"]],
			["places", ["place:/agents/agt_1"]],
		]);
	});

	it("shows an action's keys as key caps", () => {
		const nav = toCommandCentreGroups(base).find((g) => g.value === "navigation");
		expect(nav?.items[0]?.keys).toEqual(["G", "I"]);
	});
});

// The place a page publishes (#666): its group first, whatever the `where` of its actions.
const act = (id: string, group: ActionGroup, where = "global") =>
	defineAction({
		id,
		group,
		label: "nav.work",
		where,
		command: () => NavigateCommand({ path: "/" }),
	});
const close = act("thread.close", "thread", "thread");
const muteThread = act("thread.mute", "thread");
const muteChannel = act("channel.mute", "channel");
const startThread = act("channel.start", "channel", "channel");
const approve = act("ask.approve", "inbox", "ask");
// What a list publishes while a row is selected: on screen, but not the place.
const listNext = act("list.next", "navigation", "list");

const withPlace = (
	place: ActionPlace | null,
	parent: ActionPlace | null = null,
	actions = [listNext, inbox, work, close, muteThread, muteChannel, startThread, approve],
) => toCommandCentreGroups({ ...base, actions, place: { place, parent } });

describe("toCommandCentreGroups: the place first", () => {
	it("starts a thread with This thread, holding its actions whatever their where", () => {
		const groups = withPlace("thread");
		expect(groups[0]?.value).toBe("place:thread");
		expect(groups[0]?.label).toBe(translate("actionPlace.thread"));
		expect(groups[0]?.items.map((i) => i.id)).toEqual([
			"action:thread.close",
			"action:thread.mute",
		]);
	});

	it("starts a channel with This channel, even when a list's actions are on screen", () => {
		const groups = withPlace("channel");
		expect(groups[0]?.label).toBe(translate("actionPlace.channel"));
		expect(groups[0]?.items.map((i) => i.id)).toEqual([
			"action:channel.mute",
			"action:channel.start",
		]);
		// The list's `j`/`k` don't decide the first group: they stay in Navigation.
		expect(groups.findIndex((g) => g.value === "navigation")).toBeGreaterThan(0);
	});

	it("puts the channel second in a thread inside a channel", () => {
		const groups = withPlace("thread", "channel");
		expect(groups.slice(0, 2).map((g) => g.label)).toEqual([
			translate("actionPlace.thread"),
			translate("actionPlace.channel"),
		]);
	});

	it("starts the inbox with the selected item's actions", () => {
		const groups = withPlace("inbox");
		expect(groups[0]?.label).toBe(translate("actionPlace.inbox"));
		expect(groups[0]?.items.map((i) => i.id)).toEqual(["action:ask.approve"]);
	});

	it("keeps recent items after the place and takes them out of its section once", () => {
		const groups = toCommandCentreGroups({
			...base,
			actions: [close, muteThread, inbox],
			recents: ["action:thread.mute", "action:nav.inbox"],
			place: { place: "thread", parent: null },
		});
		expect(ids(groups).slice(0, 3)).toEqual(
			[
				["place:thread", ["action:thread.close", "action:thread.mute"]],
				["recent", ["action:nav.inbox"]],
			].concat([["places", ["place:/channels/dev", "place:/agents/agt_1"]]]),
		);
	});

	it("starts with the usual groups when the place has no runnable action", () => {
		expect(withPlace("thread", null, [inbox, work])[0]?.value).toBe("navigation");
	});
});

describe("toCommandCentreGroups: typing with a place", () => {
	const same = (id: string, group: ActionGroup) =>
		defineAction({
			id,
			group,
			label: "nav.work",
			where: "global",
			command: () => NavigateCommand({ path: "/" }),
		});

	it("lets the place's action win a tie", () => {
		const other = same("app.other", "app");
		const mine = same("thread.mine", "thread");
		const rank = (place: ActionPlace | null) =>
			toCommandCentreGroups({
				...base,
				actions: [other, mine],
				places: [],
				query: "work",
				place: { place, parent: null },
			})[0]?.items.map((i) => i.id);
		expect(rank(null)).toEqual(["action:app.other", "action:thread.mine"]);
		expect(rank("thread")).toEqual(["action:thread.mine", "action:app.other"]);
	});

	it("never lets the boost beat a better match", () => {
		const better = defineAction({
			id: "app.better",
			group: "app",
			label: "nav.work",
			where: "global",
			command: () => NavigateCommand({ path: "/" }),
		});
		const worse = defineAction({
			id: "thread.worse",
			group: "thread",
			label: "nav.sessions",
			where: "global",
			command: () => NavigateCommand({ path: "/" }),
		});
		const found = toCommandCentreGroups({
			...base,
			actions: [worse, better],
			places: [],
			query: "work",
			place: { place: "thread", parent: null },
		});
		expect(found[0]?.items[0]?.id).toBe("action:app.better");
	});
});

describe("toCommandCentreGroups with a search", () => {
	it("is one flat list without subheadings, with the group as each row's hint", () => {
		const groups = toCommandCentreGroups({ ...base, query: "inb" });
		expect(ids(groups)).toEqual([
			["found", ["action:nav.inbox"]],
			["search", ["search:inb"]],
		]);
		expect(groups[0]?.label).toBe("");
		expect(groups[0]?.items[0]?.hint).toBe(translate("actionGroup.navigation"));
	});

	it("says where an action applies after its group", () => {
		const [found] = toCommandCentreGroups({ ...base, query: "sessions" });
		expect(found?.items[0]?.hint).toBe(
			translate("commandCentre.actionHint", {
				area: translate("actionGroup.thread"),
				where: translate("keyboard.where.thread"),
			}),
		);
	});

	it("finds a place by its label or its hint", () => {
		expect(ids(toCommandCentreGroups({ ...base, query: "dev" }))).toEqual([
			["found", ["place:/channels/dev"]],
			["search", ["search:dev"]],
		]);
		expect(ids(toCommandCentreGroups({ ...base, query: "anna/agent" }))).toEqual([
			["found", ["place:/agents/agt_1"]],
			["search", ["search:anna/agent"]],
		]);
	});

	it("ranks actions and places together, best match first, so enter runs the best match", () => {
		const place: Place = {
			id: "place:/channels/work",
			kind: "channel",
			label: "#work",
			hint: "",
			path: "/channels/work",
		};
		const mixed = toCommandCentreGroups({
			...base,
			places: [place, ...places],
			actions: [go("nav.sessions", "nav.sessions", "global", "navigation"), work],
			query: "work",
		});
		expect(
			mixed[0]?.items
				.map((i) => i.id)
				.slice(0, 2)
				.sort(),
		).toEqual(["action:nav.work", "place:/channels/work"]);
		expect(toCommandCentreGroups({ ...base, query: "dev" })[0]?.items[0]?.id).toBe(
			"place:/channels/dev",
		);
	});

	it("is only the search row when nothing matches, so Enter searches", () => {
		expect(ids(toCommandCentreGroups({ ...base, query: "zzzq" }))).toEqual([
			["search", ["search:zzzq"]],
		]);
	});

	it("says a place's kind and where it is", () => {
		const [group] = toCommandCentreGroups({ ...base, query: "dev" });
		expect(group?.items[0]?.hint).toBe(
			translate("commandCentre.placeHint", {
				kind: translate("commandCentre.kind.channel"),
				where: "Everything",
			}),
		);
	});
});

describe("toCommandCentreGroups: search is a command, never results", () => {
	it("ends the list with one row that searches threads for the trimmed text", () => {
		const groups = toCommandCentreGroups({ ...base, query: "  a b&c " });
		const last = groups.at(-1);
		expect(last?.items).toEqual([
			{
				id: "search:a b&c",
				label: translate("commandCentre.searchThreads", { query: "a b&c" }),
				hint: "",
				keys: [],
			},
		]);
		expect(last?.label).toBe("");
	});

	it("leaves out Search threads and messages itself while typing: the row replaces it", () => {
		const groups = toCommandCentreGroups({
			...base,
			actions: [go("search.open", "nav.work"), ...base.actions],
			query: "search",
		});
		expect(ids(groups).flatMap(([, items]) => items)).not.toContain("action:search.open");
		expect(groups.at(-1)?.items[0]?.id).toBe("search:search");
	});

	it("starts the root with search on its own, above the place's section, and out of Navigation (#687)", () => {
		const search = go("search.open", "nav.work");
		const groups = toCommandCentreGroups({
			...base,
			actions: [search, close, ...base.actions],
			sequenceOf: (id) => (id === "search.open" ? ["/"] : null),
			recents: ["action:search.open"],
			place: { place: "thread", parent: null },
		});
		expect(ids(groups)).toEqual([
			["search", ["search:"]],
			["place:thread", ["action:thread.close", "action:nav.sessions"]],
			["navigation", ["action:nav.inbox"]],
			["app", ["action:nav.work"]],
			["places", ["place:/channels/dev", "place:/agents/agt_1"]],
		]);
		expect(groups[0]).toMatchObject({
			label: "",
			items: [{ label: translate("nav.work"), hint: "", keys: ["/"] }],
		});
	});

	it("lists no search row at the root when search can't run", () => {
		expect(ids(toCommandCentreGroups(base)).map(([kind]) => kind)).not.toContain("search");
	});
});

describe("the Extensions group (#668)", () => {
	const command = (id: string, title: string, args: CatalogCommand["args"]): CatalogCommand => ({
		extensionId: "acme-flow",
		extensionName: "Acme flow",
		source: "linked",
		prompt: "",
		id,
		title,
		description: "",
		effects: "read",
		args,
	});
	const ticket = {
		id: "ticket",
		title: "Ticket",
		description: "",
		type: "integer",
		required: true,
		default: "",
		options: [],
		kinds: [],
	} as const;
	const commands = [
		command("gate", "Is this needed?", [{ ...ticket, options: [], kinds: [] }]),
		command("standup", "Write my standup", []),
	];
	const run = { ...base, commands };

	it("lists a command in its own group after the agent group, with its id and extension", () => {
		const groups = toCommandCentreGroups(run);
		const extensions = groups.find((g) => g.value === "extensions");
		expect(extensions?.label).toBe("Extensions");
		expect(extensions?.items.map((i) => [i.label, i.hint])).toEqual([
			["Is this needed?", "/gate · Acme flow"],
			["Write my standup", "/standup · Acme flow"],
		]);
	});

	it("opens the form for a command with arguments, and runs one without at once only in a thread", () => {
		const outside = toCommandCentreGroups(run).find((g) => g.value === "extensions");
		expect(outside?.items.map((i) => i.id)).toEqual([
			"extension:form:acme-flow/gate",
			"extension:form:acme-flow/standup",
		]);
		const inThread = toCommandCentreGroups({ ...run, inThread: true }).find(
			(g) => g.value === "extensions",
		);
		expect(inThread?.items.map((i) => i.id)).toEqual([
			"extension:form:acme-flow/gate",
			"extension:run:acme-flow/standup",
		]);
	});

	it("finds a command by its title or id while typing, among the other matches", () => {
		const byTitle = toCommandCentreGroups({ ...run, query: "is this needed" });
		expect(byTitle[0]?.items[0]?.id).toBe("extension:form:acme-flow/gate");
		const byId = toCommandCentreGroups({ ...run, query: "standup" });
		expect(byId[0]?.items[0]?.id).toBe("extension:form:acme-flow/standup");
	});

	it("has no group while the catalog is empty", () => {
		expect(toCommandCentreGroups({ ...base, commands: [] }).map((g) => g.value)).not.toContain(
			"extensions",
		);
	});
});
