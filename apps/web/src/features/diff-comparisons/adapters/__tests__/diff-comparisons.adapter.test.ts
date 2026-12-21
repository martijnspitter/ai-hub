import { describe, expect, it } from "vitest";
import { createDiffComparisonsAdapter } from "../diff-comparisons.adapter";

describe("the diff comparisons adapter (#849)", () => {
	it("posts the earlier version to the later one's comparison and gives the comparison's id", async () => {
		const calls: unknown[] = [];
		const client = {
			POST: async (path: string, init: unknown) => {
				calls.push([path, init]);
				return {
					data: { artifact: { id: "art_cmp" }, versions: [{ id: "art_cmp" }] },
					response: new Response(null, { status: 200 }),
				};
			},
		} as unknown as Parameters<typeof createDiffComparisonsAdapter>[0];
		const id = await createDiffComparisonsAdapter(client).getComparison("art_2", "art_1", "k1");
		expect(id).toBe("art_cmp");
		expect(calls).toEqual([
			[
				"/artifacts/{artifact_id}/comparison",
				{
					params: { path: { artifact_id: "art_2" }, header: { "Idempotency-Key": "k1" } },
					body: { from: "art_1" },
				},
			],
		]);
	});
});
