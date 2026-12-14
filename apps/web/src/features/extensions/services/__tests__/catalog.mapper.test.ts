import { describe, expect, it } from "vitest";
import { toCatalogCommand } from "../catalog.mapper";

const declaration = {
	id: "standup",
	title: "Write my standup",
	description: "Three lines on what my agent's threads did.",
	effects: "read" as const,
	prompt: "Write three lines on what your threads did since {{arg.since}}.",
};

describe("toCatalogCommand", () => {
	it("keeps a hub command's prompt, so the person can read it before running it (#738)", () => {
		const command = toCatalogCommand({ id: "hub", name: "Hub" }, declaration, "hub");
		expect(command.prompt).toBe(declaration.prompt);
		expect(command.args).toEqual([]);
	});

	it("never keeps one for a linked command: its prompt stays on its machine", () => {
		expect(toCatalogCommand({ id: "acme-flow", name: "Acme flow" }, declaration).prompt).toBe("");
	});
});
