import { describe, expect, it } from "vitest";
import { HubApiProblem } from "@/core/adapters/hub-api.adapter";
import { createInMemoryDiffsAdapter } from "../in-memory-diffs.adapter";

describe("the in-memory diffs adapter", () => {
	it("serves a fixture with its chain of versions", async () => {
		const record = await createInMemoryDiffsAdapter().get("art_fixture_small_2");
		expect(record.versions).toEqual(["art_fixture_small_1", "art_fixture_small_2"]);
		expect(record.document.supersedes).toBe("art_fixture_small_1");
	});

	it("refuses an unknown diff the way the hub does", async () => {
		await expect(createInMemoryDiffsAdapter().get("art_nope")).rejects.toBeInstanceOf(
			HubApiProblem,
		);
	});
});
