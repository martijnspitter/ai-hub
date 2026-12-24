import { describe, expect, it } from "vitest";
import type { Message } from "@/features/channels";
import { toMessageViewModel, toThreadMessageViewModels } from "../message.mapper";

const anna = { type: "user", id: "usr_anna", handle: "anna", display_name: "Anna" } as const;

function message(author: Message["author"]): Message {
	return {
		id: "msg_1",
		threadId: "msg_1",
		channelId: "spc_dev",
		author,
		body: "PR is up.",
		via: { harness: "pi", label: "#94 agent tokens" },
		createdAt: "2026-12-01T10:05:00Z",
		version: 1,
	};
}

describe("toMessageViewModel", () => {
	it("shows an agent's message as written on behalf of its owner (ADR-0027)", () => {
		const view = toMessageViewModel(
			message({
				type: "agent",
				id: "agt_anna",
				handle: "anna/agent",
				display_name: "Anna's agent",
				on_behalf_of: anna,
			}),
		);
		expect(view.author.label).toBe("Anna's agent · on behalf of Anna");
		expect(view.author.handle).toBe("@anna/agent");
		expect(view.author.isAgent).toBe(true);
		expect(view.provenance).toBe("pi · #94 agent tokens");
	});

	it("shows the repo the session worked in between the harness and the label (#139)", () => {
		const withRepo = {
			...message(anna),
			via: { harness: "pi", repo: "github.com/acme/web-app", label: "thread msg_1" },
		};
		expect(toMessageViewModel(withRepo).provenance).toBe("pi · acme/web-app · thread msg_1");
		expect(
			toMessageViewModel({ ...message(anna), via: { repo: "github.com/acme/web-app" } }).provenance,
		).toBe("acme/web-app");
		expect(
			toMessageViewModel({ ...message(anna), via: { harness: "claude-code", mode: "work" } })
				.provenance,
		).toBe("claude-code · work mode");
		expect(
			toMessageViewModel({
				...message(anna),
				via: { harness: "pi", mode: "talk", label: "#94 agent tokens" },
			}).provenance,
		).toBe("pi · talk mode · #94 agent tokens");
		expect(
			toMessageViewModel({
				...message(anna),
				via: { harness: "pi", mode: "talk", session_id: "ses_01jd7k6n9fexbr5q2w8y3zt4hs" },
			}).provenance,
		).toBe("pi · talk mode · session 3zt4hs");
		expect(toMessageViewModel({ ...message(anna), via: null }).provenance).toBe("");
	});

	it("shows a deleted message as its tombstone: who deleted it and when, never what it said", () => {
		const view = toMessageViewModel({
			...message(anna),
			body: "",
			deleted: { at: "2026-12-01T10:07:00Z", by: anna },
		});
		expect(view.deleted).toMatch(/^Message deleted by Anna · /);
		expect(view.body).toBe("");
		expect(toMessageViewModel(message(anna)).deleted).toBeNull();
	});

	it("marks an edited message edited, with when (#87)", () => {
		expect(toMessageViewModel(message(anna)).edited).toBeNull();
		expect(
			toMessageViewModel({ ...message(anna), version: 2, editedAt: "2026-12-01T10:40:00Z" }).edited,
		).toMatch(/^edited /);
	});

	it("says when a message the hub posted late was scheduled for (#309)", () => {
		expect(toMessageViewModel(message(anna)).scheduledFor).toBeNull();
		expect(
			toMessageViewModel({ ...message(anna), scheduledFor: "2026-12-01T10:02:00Z" }).scheduledFor,
		).toMatch(/^scheduled for /);
	});

	it("shows a person's message under their name", () => {
		const view = toMessageViewModel(message(anna));
		expect(view.author.name).toBe("Anna");
		expect(view.author.isAgent).toBe(false);
	});
});

describe("toThreadMessageViewModels", () => {
	const bob = { type: "user", id: "usr_bob", handle: "bob", display_name: "Bob" } as const;
	const at = (author: Message["author"], id: string, createdAt: string): Message => ({
		...message(author),
		id,
		createdAt,
	});

	it("lets consecutive messages from the same author within five minutes share one header (#159)", () => {
		const views = toThreadMessageViewModels([
			at(anna, "msg_1", "2026-12-01T10:00:00Z"),
			at(anna, "msg_2", "2026-12-01T10:04:59Z"),
			at(anna, "msg_3", "2026-12-01T10:10:00Z"),
			at(bob, "msg_4", "2026-12-01T10:10:30Z"),
			at(anna, "msg_5", "2026-12-01T10:11:00Z"),
		]);

		expect(views.map((view) => [view.id, view.continued])).toEqual([
			["msg_1", false],
			["msg_2", true],
			["msg_3", false],
			["msg_4", false],
			["msg_5", false],
		]);
	});

	it("gives a deleted message and the one after it their own header", () => {
		const deleted = {
			...at(anna, "msg_2", "2026-12-01T10:01:00Z"),
			body: "",
			deleted: { at: "2026-12-01T10:02:00Z", by: anna },
		};
		const views = toThreadMessageViewModels([
			at(anna, "msg_1", "2026-12-01T10:00:00Z"),
			deleted,
			at(anna, "msg_3", "2026-12-01T10:03:00Z"),
		]);

		expect(views.map((view) => view.continued)).toEqual([false, false, false]);
	});
});
