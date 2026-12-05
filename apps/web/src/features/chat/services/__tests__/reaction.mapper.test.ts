import { describe, expect, it } from "vitest";
import { toReactionChips, toReactionChoices } from "../reaction.mapper";

const anna = { type: "user", id: "usr_anna", handle: "anna", display_name: "Anna" } as const;
const bob = { type: "user", id: "usr_bob", handle: "bob", display_name: "Bob" } as const;

describe("toReactionChips", () => {
	it("counts, marks yours and names who reacted", () => {
		const [thumbs, eyes] = toReactionChips(
			[
				{ emoji: "👍", actors: [anna, bob] },
				{ emoji: "👀", actors: [bob] },
			],
			"usr_anna",
		);
		expect(thumbs).toMatchObject({
			emoji: "👍",
			count: 2,
			mine: true,
			label: "👍 2: You, Bob",
			who: "You, Bob reacted with 👍",
		});
		expect(eyes).toMatchObject({ count: 1, mine: false, who: "Bob reacted with 👀" });
	});

	it("shortens a long list of names", () => {
		const many = Array.from({ length: 7 }, (_, i) => ({
			...bob,
			id: `usr_${i}`,
			display_name: `P${i}`,
		}));
		const [chip] = toReactionChips([{ emoji: "🎉", actors: many }], null);
		expect(chip?.who).toBe("P0, P1, P2, P3, P4, +2 more reacted with 🎉");
		expect(chip?.count).toBe(7);
	});

	it("has none for a message without reactions", () => {
		expect(toReactionChips(undefined, "usr_anna")).toEqual([]);
	});
});

describe("toReactionChoices", () => {
	it("offers the six reactions and marks the ones you used", () => {
		const choices = toReactionChoices({ reactions: [{ emoji: "✅", actors: [anna] }] }, "usr_anna");
		expect(choices.map((c) => c.emoji)).toEqual(["👍", "✅", "👀", "❤️", "🎉", "❓"]);
		expect(choices.filter((c) => c.mine).map((c) => c.emoji)).toEqual(["✅"]);
		expect(choices[0]?.label).toBe("👍 ok");
	});

	it("offers none on a deleted message", () => {
		const deleted = { at: "2026-12-01T10:00:00Z", by: anna };
		expect(toReactionChoices({ deleted }, "usr_anna")).toEqual([]);
	});
});
