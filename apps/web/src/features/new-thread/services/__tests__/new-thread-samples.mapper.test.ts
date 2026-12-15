import { describe, expect, it } from "vitest";
import { newThreadSpecimens } from "../new-thread-samples.mapper";

describe("newThreadSpecimens", () => {
	const specimens = () => newThreadSpecimens();

	it("draws the channel with its repo, its members and its threads, and an empty one with none", () => {
		const { channel, emptyChannel } = specimens();
		expect(channel.name).toBe("#dev");
		expect(channel.repo).toBe("acme/web-app");
		expect(channel.shown).toHaveLength(4);
		expect(channel.moreText).toBe("+3");
		expect(channel.threads).toHaveLength(5);
		expect(channel.threads[0]?.byline).toBe("Anna · 6 replies · 12:40");
		expect(channel.threads.map((t) => t.stateLabel)).toEqual([null, null, null, null, "Closed"]);
		expect(emptyChannel.threads).toEqual([]);
	});

	it("keeps an agent a hexagon without initials, and a person a round mark with them", () => {
		const members = [...specimens().channel.shown, ...specimens().channel.more];
		expect(members.filter((m) => m.shape === "hexagon").every((m) => m.initials === null)).toBe(
			true,
		);
		expect(members.filter((m) => m.shape === "round").every((m) => m.initials !== null)).toBe(true);
		expect(members.find((m) => m.key === "annaAgent")?.handle).toBe("@anna-agent");
	});

	it("starts the empty form in the channel's repo with the title focused and nothing else", () => {
		const form = specimens().forms.empty;
		expect(form).toMatchObject({
			mode: "message",
			title: "",
			titleFocused: true,
			titleError: "",
			message: "",
			askAgent: false,
			command: null,
		});
		expect(form.repo).toBe(form.channelRepo);
	});

	it("fills the form with a title, a message, another repo and the agent asked", () => {
		const form = specimens().forms.filled;
		expect(form.title.length).toBeGreaterThan(0);
		expect(form.title.length).toBeLessThanOrEqual(120);
		expect(form.message).toMatch(/queue\.ts/);
		expect(form.repo).toBe("acme/api");
		expect(form.channelRepo).toBe("acme/web-app");
		expect(form.askAgent).toBe(true);
	});

	it("runs a command instead of a message: its arguments, one pull request chosen, no ask to the agent", () => {
		const form = specimens().forms.command;
		expect(form.mode).toBe("command");
		expect(form.command?.line).toBe("/review acme/web-app#812");
		expect(form.command?.picks.map((p) => [p.key, p.selected])).toEqual([
			["pull-812", true],
			["pull-809", false],
		]);
		// With a command the title is optional: the command line is what stands in.
		expect(form.titlePlaceholder).toBe(form.command?.line);
	});

	it("refuses a form without a title on the title, and keeps what was typed", () => {
		const form = specimens().forms.error;
		expect(form.title).toBe("");
		expect(form.titleError).toMatch(/title/i);
		expect(form.message).not.toBe("");
	});

	it("names three places for the form, each costed in focus, phone and keyboard", () => {
		const { places } = specimens();
		expect(places.map((p) => [p.letter, p.key])).toEqual([
			["A", "dialog"],
			["B", "inline"],
			["C", "panel"],
		]);
		for (const place of places) {
			expect(place.costs.map((c) => c.key)).toEqual(["focus", "phone", "keyboard"]);
		}
	});
});
