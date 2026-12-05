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
		expect(ids(groups)).toEqual([["actions", ["action:nav.inbox"]]]);
	});

	it("finds a place by its label or its hint", () => {
		expect(ids(toCommandCentreGroups({ ...base, query: "dev" }))).toEqual([
			["places", ["place:/channels/dev"]],
		]);
		expect(ids(toCommandCentreGroups({ ...base, query: "anna/agent" }))).toEqual([
			["places", ["place:/agents/agt_1"]],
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

	it("is empty when nothing matches", () => {
		expect(toCommandCentreGroups({ ...base, query: "zzzq" })).toEqual([]);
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

describe("toCommandCentreGroups with messages", () => {
	const messages = {
		state: "ready" as const,
		hits: [
			{
				path: "/channels/dev/threads/msg_1?message=msg_2",
				title: "Which migration?",
				hint: "#dev · …",
			},
		],
	};

	it("puts the hub's messages after the local matches, with Search messages first", () => {
		const groups = toCommandCentreGroups({ ...base, query: "inb", messages });
		expect(ids(groups)).toEqual([
			["actions", ["action:nav.inbox"]],
			["messages", ["search:/search?q=inb", "result:/channels/dev/threads/msg_1?message=msg_2"]],
		]);
	});

	it("still offers Search messages when nothing local matches, so Enter searches", () => {
		const groups = toCommandCentreGroups({
			...base,
			query: "zzzq",
			messages: { state: "loading", hits: [] },
		});
		expect(ids(groups)).toEqual([["messages", ["search:/search?q=zzzq"]]]);
	});

	it("says in the first item whether the search is on its way, failed, found nothing or found some", () => {
		const hintOf = (state: "loading" | "ready" | "failed", hits: typeof messages.hits) =>
			toCommandCentreGroups({ ...base, query: "x", messages: { state, hits } }).at(-1)?.items[0]
				?.hint;
		expect(hintOf("loading", [])).toBe(translate("commandCentre.messages.loading"));
		expect(hintOf("failed", [])).toBe(translate("commandCentre.messages.failed"));
		expect(hintOf("ready", [])).toBe(translate("commandCentre.messages.none"));
		expect(hintOf("ready", messages.hits)).toBe(translate("commandCentre.messages.more"));
	});

	it("encodes the query in the results path and shows it as typed, trimmed", () => {
		const [group] = toCommandCentreGroups({
			...base,
			query: " a b&c ",
			messages,
			actions: [],
			places: [],
		});
		expect(group?.items[0]).toMatchObject({
			id: "search:/search?q=a%20b%26c",
			label: translate("commandCentre.messages.search", { query: "a b&c" }),
		});
	});

	it("lists no messages without a query", () => {
		expect(ids(toCommandCentreGroups({ ...base, messages })).map(([kind]) => kind)).not.toContain(
			"messages",
		);
	});
});
