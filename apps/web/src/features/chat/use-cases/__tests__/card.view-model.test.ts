import { describe, expect, it } from "vitest";
import { toCardViewModels } from "../card.view-model";

describe("toCardViewModels", () => {
	it("draws facts@1 with its title, rows and http(s) links", () => {
		const cards = toCardViewModels([
			{
				type: "facts",
				version: 1,
				data: {
					title: "Pull request",
					rows: [
						{ label: "PR", value: "#42", link: "https://github.com/acme/web-app/pull/42" },
						{ label: "Script", value: "x", link: "javascript:alert(1)" },
					],
				},
			},
		]);
		expect(cards).toEqual([
			{
				kind: "facts@1",
				key: "0",
				title: "Pull request",
				rows: [
					{ key: "0", label: "PR", value: "#42", link: "https://github.com/acme/web-app/pull/42" },
					{ key: "1", label: "Script", value: "x", link: null },
				],
			},
		]);
	});

	it("draws status@1 with its state, steps and http(s) link, in words", () => {
		const cards = toCardViewModels([
			{
				type: "status",
				version: 1,
				data: {
					title: "#87 edit messages",
					state: "working",
					steps: [
						{ title: "Spec", state: "done" },
						{ title: "Review", state: "pending" },
					],
					link: { label: "PR #92", url: "https://github.com/acme/web-app/pull/92" },
				},
			},
			{
				type: "status",
				version: 1,
				data: {
					title: "Deploy",
					state: "failed",
					link: { label: "x", url: "javascript:alert(1)" },
				},
			},
		]);
		expect(cards).toEqual([
			{
				kind: "status@1",
				key: "0",
				title: "#87 edit messages",
				state: "Working",
				tone: "accent",
				steps: [
					{ key: "0", title: "Spec", state: "Done", tone: "success" },
					{ key: "1", title: "Review", state: "Pending", tone: "neutral" },
				],
				link: { label: "PR #92", url: "https://github.com/acme/web-app/pull/92" },
			},
			{
				kind: "status@1",
				key: "1",
				title: "Deploy",
				state: "Failed",
				tone: "danger",
				steps: [],
				link: null,
			},
		]);
	});

	it("draws link@1, table@1 and chart@1 (#89)", () => {
		const cards = toCardViewModels([
			{
				type: "link",
				version: 1,
				data: {
					kind: "pull_request",
					title: "agent CLI",
					url: "https://github.com/acme/web-app/pull/42",
					state: "merged",
					repo: "acme/web-app",
					number: 42,
				},
			},
			{
				type: "table",
				version: 1,
				data: { columns: ["Test", "Time"], rows: [["TestRebuild", "4.2s"]] },
			},
			{
				type: "chart",
				version: 1,
				data: { summary: "Faster builds.", spec: { mark: "bar" } },
			},
		]);
		expect(cards).toEqual([
			{
				kind: "link@1",
				key: "0",
				linkKind: "Pull request",
				where: "acme/web-app#42",
				title: "agent CLI",
				url: "https://github.com/acme/web-app/pull/42",
				state: { label: "Merged", tone: "success" },
			},
			{
				kind: "table@1",
				key: "1",
				caption: null,
				columns: ["Test", "Time"],
				rows: [{ key: "0", cells: ["TestRebuild", "4.2s"] }],
			},
			{ kind: "chart@1", key: "2", title: null, summary: "Faster builds.", spec: '{"mark":"bar"}' },
		]);
	});

	it("leaves out link, table and chart cards of the wrong shape", () => {
		expect(
			toCardViewModels([
				{ type: "link", version: 1, data: { kind: "branch", title: "x", url: "https://e.test" } },
				{
					type: "link",
					version: 1,
					data: { kind: "issue", title: "x", url: "javascript:alert(1)" },
				},
				{ type: "table", version: 1, data: { columns: ["a"], rows: [[1]] } },
				{ type: "chart", version: 1, data: { summary: "s", spec: "not a spec" } },
			]),
		).toEqual([]);
	});

	it("leaves out types it doesn't know and data of the wrong shape: the body stands for them", () => {
		expect(
			toCardViewModels([
				{ type: "progress", version: 1, data: { state: "running" } },
				{ type: "status", version: 1, data: { title: "Deploy", state: "running" } },
				{
					type: "status",
					version: 1,
					data: { title: "Deploy", state: "done", steps: [{ title: "a" }] },
				},
				{ type: "facts", version: 2, data: { rows: [] } },
				{ type: "facts", version: 1, data: { rows: [{ label: "a", value: 3 }] } },
				{ type: "facts", version: 1, data: null },
			]),
		).toEqual([]);
		expect(toCardViewModels(undefined)).toEqual([]);
	});
	describe("approval@1 (#90)", () => {
		const anna = { id: "usr_anna", handle: "anna", display_name: "Anna" };
		const agent = { id: "agt_anna", handle: "anna/agent", display_name: "Anna's agent" };
		const approval = (data: Record<string, unknown>) => [
			{
				type: "approval",
				version: 1,
				data: {
					ask_id: "ask_1",
					kind: "approve",
					state: "open",
					consequence: "Deploys v2.",
					asked_by: agent,
					asked_for: [anna],
					options: [{ answer: "approve", confirm: true }, { answer: "deny" }],
					...data,
				},
			},
		];

		it("gives the people asked buttons while it is open; an irreversible answer is marked", () => {
			const [card] = toCardViewModels(approval({}), { meId: "usr_anna", confirming: null });
			expect(card).toMatchObject({
				kind: "approval@1",
				askId: "ask_1",
				state: { label: "Waiting for an answer", tone: "accent" },
				asked: "Anna's agent asks Anna",
				consequence: "Anna's agent says: Deploys v2.",
				options: [
					{ answer: "approve", label: "Approve", variant: "primary", confirm: true },
					{ answer: "deny", label: "Deny", variant: "secondary", confirm: false },
				],
				status: "Waiting for Anna",
				confirming: null,
			});
		});

		it("gives nobody else buttons, and asks you to confirm an answer that can't be undone", () => {
			const [other] = toCardViewModels(approval({}), { meId: "usr_bob", confirming: null });
			expect(other).toMatchObject({ options: [], confirming: null });
			const [confirming] = toCardViewModels(approval({}), {
				meId: "usr_anna",
				confirming: { askId: "ask_1", answer: "approve" },
			});
			expect(confirming).toMatchObject({ confirming: "“Approve” can't be undone. Answer it?" });
		});

		it("shows the answer once answered, and that nobody answered once expired, without buttons", () => {
			const [answered] = toCardViewModels(
				approval({
					state: "answered",
					answer: "deny",
					answered_by: anna,
					answered_at: "2026-12-01T10:40:00Z",
				}),
				{ meId: "usr_anna", confirming: null },
			);
			expect(answered).toMatchObject({
				state: { label: "Denied", tone: "danger" },
				options: [],
			});
			expect((answered as { status: string }).status).toMatch(/^Denied by Anna · /);
			const [expired] = toCardViewModels(approval({ state: "expired" }), {
				meId: "usr_anna",
				confirming: null,
			});
			expect(expired).toMatchObject({
				state: { label: "Expired" },
				status: "Expired without an answer",
			});
		});

		it("shows a wake-up's consequence as the hub's, a choice's options as they are, and leaves bad data out", () => {
			const [wake] = toCardViewModels(approval({ kind: "wake", consequence: "It wakes up." }));
			expect(wake).toMatchObject({ consequence: "What happens: It wakes up.", options: [] });
			const [choice] = toCardViewModels(
				approval({
					kind: "choice",
					consequence: undefined,
					options: [{ answer: "deny" }, { answer: "b" }],
				}),
				{ meId: "usr_anna", confirming: null },
			);
			expect(choice).toMatchObject({
				consequence: null,
				options: [{ label: "deny" }, { label: "b" }],
			});
			expect(toCardViewModels(approval({ state: "cancelled" }))).toEqual([]);
		});
	});
});
