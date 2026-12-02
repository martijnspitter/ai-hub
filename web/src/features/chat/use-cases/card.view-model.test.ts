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
});
