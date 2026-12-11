import { describe, expect, it } from "vitest";
import { defineAction } from "@/core/actions/action";
import { ActionRegistry } from "@/core/actions/action-registry";
import { type AnyCommand, defineCommand } from "@/core/commands/command";
import type { ICommandBus } from "@/core/commands/command-bus";
import { NavigateCommand } from "@/core/commands/navigate.command";
import { ActionService } from "@/core/services/action.service";
import { ChangeCommandCentreCommand } from "../../commands/change-command-centre.command";
import { RememberRecentCommand } from "../../commands/remember-recent.command";
import { CommandCentreService } from "../command-centre.service";

const Ping = defineCommand<void, void>("ping", "local");

function setup() {
	const executed: AnyCommand[] = [];
	const bus: ICommandBus = {
		execute: async (command) => {
			executed.push(command);
			return { ok: true, value: undefined } as never;
		},
	};
	const registry = new ActionRegistry().register(
		defineAction({
			id: "nav.open",
			label: "nav.work",
			where: "global",
			command: ({ data }) => (data.path ? NavigateCommand({ path: data.path }) : null),
		}),
		defineAction({
			id: "commandCentre.push",
			label: "nav.work",
			where: "global",
			command: ({ data }) =>
				data.view
					? ChangeCommandCentreCommand({ push: { view: data.view, query: data.query ?? "" } })
					: null,
		}),
		defineAction({
			id: "search.openResult",
			label: "nav.work",
			where: "global",
			command: ({ data }) => (data.path ? NavigateCommand({ path: `${data.path}#open` }) : null),
		}),
		defineAction({ id: "ping", label: "nav.work", where: "global", command: () => Ping() }),
		defineAction({
			id: "needs.ask",
			label: "nav.work",
			where: "ask",
			command: (context) => (context.data.askId ? Ping() : null),
		}),
	);
	return {
		executed,
		service: new CommandCentreService(bus, registry, new ActionService(bus, registry)),
	};
}

const context = { contexts: [], data: {} };

describe("CommandCentreService.run", () => {
	it("closes the command centre, runs the action's command and remembers the item", async () => {
		const { executed, service } = setup();

		await service.run("action:ping", context);

		expect(executed).toEqual([
			ChangeCommandCentreCommand({ panel: null, reset: true }),
			Ping(),
			RememberRecentCommand("action:ping"),
		]);
	});

	it("goes to a place through the nav.open action", async () => {
		const { executed, service } = setup();

		await service.run("place:/channels/dev", context);

		expect(executed).toEqual([
			ChangeCommandCentreCommand({ panel: null, reset: true }),
			NavigateCommand({ path: "/channels/dev" }),
			RememberRecentCommand("place:/channels/dev"),
		]);
	});

	it("drills into the search view with the typed text, through commandCentre.push: it stays open, remembers nothing", async () => {
		const { executed, service } = setup();

		await service.run("search:a:b", context);

		expect(executed).toEqual([
			ChangeCommandCentreCommand({ push: { view: "search", query: "a:b" } }),
		]);
	});

	it("opens a message result through the search.openResult action, remembering nothing", async () => {
		const { executed, service } = setup();

		await service.run("result:/channels/dev/threads/msg_1?message=msg_2", context);

		expect(executed).toEqual([
			ChangeCommandCentreCommand({ panel: null, reset: true }),
			NavigateCommand({ path: "/channels/dev/threads/msg_1?message=msg_2#open" }),
		]);
	});

	it("remembers nothing when the action can't run in this context", async () => {
		const { executed, service } = setup();

		await service.run("action:needs.ask", context);
		await service.run("action:gone", context);

		expect(executed).toEqual([
			ChangeCommandCentreCommand({ panel: null, reset: true }),
			ChangeCommandCentreCommand({ panel: null, reset: true }),
		]);
	});
});

describe("CommandCentreService.runItem", () => {
	it("closes the command centre, then runs the item's action with its values", async () => {
		const { executed, service } = setup();

		await service.runItem({
			actionId: "nav.open",
			data: { path: "/inbox" },
			label: "nav.work",
		});

		expect(executed).toEqual([
			ChangeCommandCentreCommand({ panel: null, reset: true }),
			NavigateCommand({ path: "/inbox" }),
		]);
	});

	it("stays open when the action says so", async () => {
		const { executed, service } = setup();

		await service.runItem({
			actionId: "nav.open",
			data: { path: "/inbox" },
			label: "nav.work",
			stays: true,
		});

		expect(executed).toEqual([NavigateCommand({ path: "/inbox" })]);
	});
});
