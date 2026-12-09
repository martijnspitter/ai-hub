import { describe, expect, it } from "vitest";
import type { CardViewModel, EventLineViewModel } from "../../types/card.types";
import { EVENT_FOLD_AT, toEventRuns } from "../event-run.mapper";

const event: CardViewModel = {
	kind: "external_event@1",
	key: "0",
	source: "GitHub",
	icon: "pullRequest",
	comment: null,
	line: "GitHub · Pull request acme/web-app#1 merged",
	state: { label: "Merged", tone: "accent" },
	title: null,
	withheld: null,
	url: null,
};
const line = (id: string): EventLineViewModel => ({ id, mentions: [], cards: [event] });
const message = (id: string): EventLineViewModel => ({ id, mentions: [], cards: [] });
const run = (n: number) => Array.from({ length: n }, (_, i) => line(`evt_${i}`));

describe("toEventRuns", () => {
	it("keeps a message as a message row, and a short run of event lines as one unfolded row", () => {
		const rows = toEventRuns([message("a"), ...run(EVENT_FOLD_AT - 1), message("b")]);
		expect(rows.map((row) => row.kind)).toEqual(["message", "events", "message"]);
		expect(rows[1]).toMatchObject({ folded: false, key: "evt_0" });
	});

	it("folds a long run into one row that says how many and from where", () => {
		const rows = toEventRuns([message("a"), ...run(EVENT_FOLD_AT)]);
		expect(rows[1]).toMatchObject({
			kind: "events",
			folded: true,
			label: `${EVENT_FOLD_AT} events from GitHub`,
		});
	});

	it("never joins event lines a message separates", () => {
		const rows = toEventRuns([...run(EVENT_FOLD_AT - 1), message("a"), ...run(EVENT_FOLD_AT - 1)]);
		expect(rows.map((row) => row.kind)).toEqual(["events", "message", "events"]);
		expect(rows.every((row) => row.kind === "message" || !row.folded)).toBe(true);
	});
});
