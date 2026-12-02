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
