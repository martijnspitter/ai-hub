import { describe, expect, it } from "vitest";
import { defineAction } from "@/core/actions/action";
import { NavigateCommand } from "@/core/commands/navigate.command";
import { hasWhereLabel, toKeyboardHelpSections } from "../keyboard-help.mapper";

const act = (id: string, where: string) =>
	defineAction({ id, label: "nav.work", where, command: () => NavigateCommand({ path: "/" }) });

describe("toKeyboardHelpSections", () => {
	it("lists every action under its context, global first, with its keys", () => {
		const sections = toKeyboardHelpSections(
			[act("t.close", "thread"), act("g.work", "global"), act("g.inbox", "global")],
			(id) => (id === "g.work" ? ["g", "w"] : id === "t.close" ? ["escape"] : null),
			false,
		);
		expect(sections.map((s) => [s.where, s.rows.map((r) => [r.id, r.keys])])).toEqual([
			[
				"global",
				[
					["g.work", ["G", "W"]],
					["g.inbox", []],
				],
			],
			["thread", [["t.close", ["Esc"]]]],
		]);
	});

	it("knows the contexts it has a label for", () => {
		expect(hasWhereLabel("thread")).toBe(true);
		expect(hasWhereLabel("nope")).toBe(false);
	});
});
