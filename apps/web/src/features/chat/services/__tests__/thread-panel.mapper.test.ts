import { describe, expect, it } from "vitest";
import type { AuthorViewModel } from "../../types/author.types";
import type { CardViewModel } from "../../types/card.types";
import type { MessageViewModel } from "../../types/message.types";
import { toThreadPanelViewModel } from "../thread-panel.mapper";

const author = (handle: string, isAgent = false): AuthorViewModel => ({
	kind: isAgent ? "agent" : "person",
	name: handle,
	handle: `@${handle}`,
	onBehalfOf: null,
	initials: isAgent ? null : handle.slice(0, 1).toUpperCase(),
	shape: isAgent ? "hexagon" : "round",
	isAgent,
	agentId: null,
	unit: "1",
	label: handle,
});

const message = (
	id: string,
	handle: string,
	cards: readonly CardViewModel[] = [],
	deleted: string | null = null,
): MessageViewModel => ({
	id,
	author: author(handle),
	provenance: "",
	time: `time ${id}`,
	continued: false,
	edited: null,
	body: "",
	answer: null,
	cards,
	deleted,
	reactions: [],
	choices: [],
});

const link = (url: string, label: string): CardViewModel => ({
	kind: "link@1",
	key: url,
	linkKind: "Pull request",
	where: "acme/web-app#42",
	title: "Retry uploads",
	url,
	state: { label, tone: "accent" },
});

const status = (key: string, state: string): CardViewModel => ({
	kind: "status@1",
	key,
	title: "Retry uploads",
	state,
	tone: "accent",
	steps: [],
	link: null,
});

describe("toThreadPanelViewModel", () => {
	it("lists each participant once, in the order they first wrote", () => {
		const panel = toThreadPanelViewModel([
			message("m1", "anna"),
			message("m2", "bob"),
			message("m3", "anna"),
		]);
		expect(panel.participants.map((p) => p.key)).toEqual(["@anna", "@bob"]);
	});

	it("lists a linked item once, with the state of its newest card", () => {
		const panel = toThreadPanelViewModel([
			message("m1", "anna", [link("https://x/pull/42", "Open")]),
			message("m2", "anna", [link("https://x/pull/42", "Merged")]),
		]);
		expect(panel.linked).toHaveLength(1);
		expect(panel.linked[0]?.state?.label).toBe("Merged");
	});

	it("keeps every status card as the session log, oldest first", () => {
		const panel = toThreadPanelViewModel([
			message("m1", "anna", [status("a", "Working")]),
			message("m2", "anna", [status("a", "Done")]),
		]);
		expect(panel.log.map((entry) => [entry.state, entry.time])).toEqual([
			["Working", "time m1"],
			["Done", "time m2"],
		]);
	});

	it("ignores deleted messages", () => {
		const panel = toThreadPanelViewModel([message("m1", "anna", [], "Message deleted")]);
		expect(panel.participants).toEqual([]);
	});
});

describe("toThreadPanelViewModel: mentioned items", () => {
	const withBody = (body: string): MessageViewModel => ({ ...message("m1", "anna"), body });

	it("lists what bodies mention once each, never from code", () => {
		const panel = toThreadPanelViewModel(
			[
				withBody("Fixed in https://github.com/acme/web-app/pull/42 and `acme/api#1`."),
				withBody("Also acme/web-app#42 and #7\n```\nacme/api#2\n```"),
			],
			"github.com/acme/web-app",
		);
		expect(panel.linked.map((item) => [item.title, item.kind, item.url])).toEqual([
			["acme/web-app#42", "Pull request", "https://github.com/acme/web-app/pull/42"],
			["acme/web-app#7", "Pull request or issue", "https://github.com/acme/web-app/issues/7"],
		]);
	});

	it("leaves #7 out without a repo, and a card wins over its mention", () => {
		const url = "https://github.com/acme/web-app/pull/42";
		const panel = toThreadPanelViewModel([
			withBody(`#7 ${url}`),
			message("m2", "bob", [link(url, "Merged")]),
		]);
		expect(panel.linked).toHaveLength(1);
		expect(panel.linked[0]?.state?.label).toBe("Merged");
	});
});
