import { describe, expect, it } from "vitest";
import { defineAction } from "@/core/actions/action";
import type { ActionGroup } from "@/core/actions/action-groups";
import { NavigateCommand } from "@/core/commands/navigate.command";
import { hasWhereLabel, toKeyboardHelpSections } from "../keyboard-help.mapper";

const act = (id: string, where: string, group: ActionGroup = "app") =>
	defineAction({
		id,
		group,
		label: "nav.work",
		where,
		command: () => NavigateCommand({ path: "/" }),
	});

describe("toKeyboardHelpSections", () => {
	it("lists every action under its group in the command centre's order, with its keys", () => {
		const sections = toKeyboardHelpSections(
			[
				act("g.work", "global"),
				act("t.close", "thread", "thread"),
				act("g.inbox", "global", "navigation"),
			],
			(id) => (id === "g.work" ? ["g", "w"] : id === "t.close" ? ["escape"] : null),
			false,
		);
		expect(sections.map((s) => [s.group, s.rows.map((r) => [r.id, r.keys])])).toEqual([
			["navigation", [["g.inbox", []]]],
			["thread", [["t.close", ["Esc"]]]],
			["app", [["g.work", ["G", "W"]]]],
		]);
	});

	it("says where the keys work on rows that aren't everywhere", () => {
		const [thread, app] = toKeyboardHelpSections(
			[act("t.close", "thread", "thread"), act("g.work", "global")],
			() => null,
			false,
		);
		expect(thread?.rows[0]?.where).toBe("In a thread");
		expect(app?.rows[0]?.where).toBe("");
	});

	it("knows the contexts it has a label for", () => {
		expect(hasWhereLabel("thread")).toBe(true);
		expect(hasWhereLabel("nope")).toBe(false);
	});
});
