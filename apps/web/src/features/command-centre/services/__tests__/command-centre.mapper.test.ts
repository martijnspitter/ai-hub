import { describe, expect, it } from "vitest";
import { defineAction } from "@/core/actions/action";
import { NavigateCommand } from "@/core/commands/navigate.command";
import { translate } from "@/core/i18n/translate";
import type { Place } from "../../types/command-centre.types";
import { toCommandCentreGroups } from "../command-centre.mapper";

const go = (id: string, label: "nav.inbox" | "nav.work" | "nav.sessions", where = "global") =>
	defineAction({ id, label, where, command: () => NavigateCommand({ path: "/" }) });

const inbox = go("nav.inbox", "nav.inbox");
const work = go("nav.work", "nav.work");
const agent = go("nav.sessions", "nav.sessions", "thread");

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
	it("suggests the view's own actions first, then the global ones and some places", () => {
		expect(ids(toCommandCentreGroups(base))).toEqual([
			["suggested", ["action:nav.sessions"]],
			["actions", ["action:nav.inbox", "action:nav.work"]],
			["places", ["place:/channels/dev", "place:/agents/agt_1"]],
		]);
	});

	it("lists recent items once, in the recent group", () => {
		const groups = toCommandCentreGroups({
			...base,
			recents: ["place:/channels/dev", "action:nav.work", "action:gone"],
		});
		expect(ids(groups)).toEqual([
			["suggested", ["action:nav.sessions"]],
			["recent", ["place:/channels/dev", "action:nav.work"]],
			["actions", ["action:nav.inbox"]],
			["places", ["place:/agents/agt_1"]],
		]);
	});

	it("shows an action's keys as key caps", () => {
		const [, actions] = toCommandCentreGroups(base);
		expect(actions?.items[0]?.keys).toEqual(["G", "I"]);
	});
});

describe("toCommandCentreGroups with a search", () => {
	it("finds actions and places that fuzzy-match, best first", () => {
		const groups = toCommandCentreGroups({ ...base, query: "inb" });
		expect(ids(groups)).toEqual([
			["actions", ["action:nav.inbox"]],
			["search", ["search:inb"]],
		]);
	});

	it("finds a place by its label or its hint", () => {
		expect(ids(toCommandCentreGroups({ ...base, query: "dev" }))).toEqual([
			["places", ["place:/channels/dev"]],
			["search", ["search:dev"]],
		]);
		expect(ids(toCommandCentreGroups({ ...base, query: "anna/agent" }))).toEqual([
			["places", ["place:/agents/agt_1"]],
			["search", ["search:anna/agent"]],
		]);
	});

	it("puts the group with the best match first, so enter runs the best match", () => {
		const groups = toCommandCentreGroups({
			...base,
			actions: [go("nav.sessions", "nav.sessions"), ...base.actions],
			query: "dev",
		});
		expect(groups[0]?.value).toBe("places");
		const byAction = toCommandCentreGroups({ ...base, query: "work" });
		expect(byAction[0]?.value).toBe("actions");
	});

	it("is only the search row when nothing matches, so Enter searches", () => {
		expect(ids(toCommandCentreGroups({ ...base, query: "zzzq" }))).toEqual([
			["search", ["search:zzzq"]],
		]);
	});

	it("labels groups and place kinds from the translations", () => {
		const [group] = toCommandCentreGroups({ ...base, query: "dev" });
		expect(group?.label).toBe(translate("commandCentre.group.places"));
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

	it("leaves out Search threads… itself while typing: the row replaces it", () => {
		const groups = toCommandCentreGroups({
			...base,
			actions: [go("search.open", "nav.work"), ...base.actions],
			query: "search",
		});
		expect(ids(groups).flatMap(([, items]) => items)).not.toContain("action:search.open");
		expect(groups.at(-1)?.items[0]?.id).toBe("search:search");
	});

	it("lists no search row without a query", () => {
		expect(ids(toCommandCentreGroups(base)).map(([kind]) => kind)).not.toContain("search");
	});
});
