import { describe, expect, it } from "vitest";
import { toCardViewModels } from "./card.view-model";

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
				{ type: "status", version: 1, data: { state: "running" } },
				{ type: "facts", version: 2, data: { rows: [] } },
				{ type: "facts", version: 1, data: { rows: [{ label: "a", value: 3 }] } },
				{ type: "facts", version: 1, data: null },
			]),
		).toEqual([]);
		expect(toCardViewModels(undefined)).toEqual([]);
	});
});
