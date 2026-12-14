import { describe, expect, it } from "vitest";
import type { CatalogCommand } from "@/features/extensions";
import type { HubExtension } from "../../types/hub-commands.types";
import { toAdminExtensions, toMemberExtensions, toWithdrawalDialog } from "../hub-commands.mapper";

const defaults: HubExtension = {
	id: "hub",
	name: "Hub",
	version: "1.2.0",
	isDefault: true,
	offeredBy: null,
	offeredAt: null,
	commands: [
		{
			id: "standup",
			title: "Write my standup",
			description: "Three lines on what my agent's threads did.",
			prompt: "Write three lines.",
			enabled: false,
		},
		{
			id: "review",
			title: "Review a pull request",
			description: "",
			prompt: "Review it.",
			enabled: true,
		},
	],
};

const oncall: HubExtension = {
	id: "acme-oncall",
	name: "On-call",
	version: "1.2.0",
	isDefault: false,
	offeredBy: "usr_anna",
	offeredAt: "2026-12-15T09:00:00Z",
	commands: [
		{
			id: "handover",
			title: "Write the on-call handover",
			description: "What happened this week, what is still open.",
			prompt: "Write the handover.",
			enabled: true,
		},
		{
			id: "review",
			title: "Review the incident",
			description: "",
			prompt: "Review the incident.",
			enabled: true,
		},
	],
};

describe("toAdminExtensions (#738)", () => {
	it("lists the default set first with its badge and no Withdraw, then the offered ones with who offered them and when", () => {
		const [hub, offered] = toAdminExtensions([defaults, oncall], { usr_anna: "Anna" });
		expect(hub).toMatchObject({
			id: "hub",
			name: "Hub",
			version: "v1.2.0",
			badge: "Default",
			offered: "",
			offeredAt: null,
			canWithdraw: false,
		});
		expect(offered).toMatchObject({
			id: "acme-oncall",
			badge: "",
			offered: "Offered by Anna · Dec 15, 2026",
			offeredAt: "2026-12-15T09:00:00Z",
			canWithdraw: true,
			withdrawLabel: "Withdraw On-call",
		});
	});

	it("says only when, until it knows who offered it", () => {
		expect(toAdminExtensions([oncall], {})[0]?.offered).toBe("Offered Dec 15, 2026");
	});

	it("gives every command its switch, named by its title, and says whether it is on", () => {
		const [hub] = toAdminExtensions([defaults], {});
		expect(hub?.commands.map((c) => [c.key, c.switchLabel, c.enabled, c.state])).toEqual([
			["hub/standup", "Write my standup", false, "Off"],
			["hub/review", "Review a pull request", true, "On"],
		]);
		expect(hub?.commands[0]?.prompt).toBe("Write three lines.");
	});

	it("types a command with its extension when two of the hub's share its id", () => {
		const rows = toAdminExtensions([defaults, oncall], {}).flatMap((e) =>
			e.commands.map((c) => c.slash),
		);
		expect(rows).toEqual(["/standup", "/hub/review", "/handover", "/acme-oncall/review"]);
	});
});

describe("toMemberExtensions (#738)", () => {
	const command = (over: Partial<CatalogCommand>): CatalogCommand => ({
		extensionId: "hub",
		extensionName: "Hub",
		source: "hub",
		id: "summarize",
		title: "Summarize this thread",
		description: "",
		effects: "read",
		args: [],
		prompt: "Summarize.",
		...over,
	});

	it("groups the hub's commands by extension in the hub's order, read-only, and leaves out linked ones", () => {
		const extensions = toMemberExtensions([
			command({}),
			command({ id: "gate", title: "Is this needed?" }),
			command({ extensionId: "acme-oncall", extensionName: "On-call", id: "handover" }),
			command({ extensionId: "acme-flow", extensionName: "Acme flow", source: "linked" }),
		]);
		expect(extensions.map((e) => [e.id, e.name, e.badge, e.canWithdraw, e.version])).toEqual([
			["hub", "Hub", "Default", false, ""],
			["acme-oncall", "On-call", "", false, ""],
		]);
		expect(extensions[0]?.commands.map((c) => [c.slash, c.prompt])).toEqual([
			["/summarize", "Summarize."],
			["/gate", "Summarize."],
		]);
	});

	it("is empty when an admin turned every one off", () => {
		expect(toMemberExtensions([])).toEqual([]);
	});
});

describe("toWithdrawalDialog", () => {
	it("names the extension and says what is lost", () => {
		expect(toWithdrawalDialog({ extensionId: "acme-oncall", name: "On-call" })).toEqual({
			title: "Withdraw On-call?",
			description:
				"Its commands leave everyone's list, and a run still waiting for an agent fails. Offering it again needs a newer version.",
		});
		expect(toWithdrawalDialog(null)).toEqual({ title: "", description: "" });
	});
});
