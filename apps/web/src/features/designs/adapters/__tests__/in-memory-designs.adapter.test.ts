import { describe, expect, it } from "vitest";
import { HubApiProblem } from "@/core/adapters/hub-api.adapter";
import { createInMemoryDesignsAdapter } from "../in-memory-designs.adapter";

describe("the in-memory designs adapter", () => {
	it("serves the sample designs, with the version chain of one that has versions", async () => {
		const adapter = createInMemoryDesignsAdapter(false);
		const second = await adapter.get("art_sample_compact_2");
		expect(second).toMatchObject({
			kind: "design",
			supersedes: "art_sample_compact_1",
			versions: ["art_sample_compact_1", "art_sample_compact_2"],
		});
		expect((await adapter.get("art_sample_withdrawn")).withdrawnAt).not.toBeNull();
	});

	it("says the hub's content URL, or a data: URL in the dev server", async () => {
		expect((await createInMemoryDesignsAdapter(false).get("art_sample_roomy")).contentUrl).toBe(
			"/v1/artifacts/art_sample_roomy/content",
		);
		expect((await createInMemoryDesignsAdapter(true).get("art_sample_roomy")).contentUrl).toMatch(
			/^data:text\/html;charset=utf-8,/,
		);
	});

	it("refuses an artifact it doesn't know like the hub does", async () => {
		await expect(createInMemoryDesignsAdapter(false).get("art_nope")).rejects.toBeInstanceOf(
			HubApiProblem,
		);
	});
});
