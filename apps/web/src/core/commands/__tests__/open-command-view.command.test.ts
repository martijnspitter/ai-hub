import { describe, expect, it } from "vitest";
import { OpenCommandViewCommand } from "../open-command-view.command";

describe("OpenCommandViewCommand", () => {
	it("carries the view and the text to land in it with", () => {
		const command = OpenCommandViewCommand({ view: "search", query: "in:#dev" });
		expect(command.type).toBe("open_command_view");
		expect(command.payload).toEqual({ view: "search", query: "in:#dev" });
	});
});
