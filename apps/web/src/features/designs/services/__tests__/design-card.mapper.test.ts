import { describe, expect, it } from "vitest";
import type { Artifact } from "../../types/design.types";
import { toDesignEntries, toDesignTile } from "../design-card.mapper";

const entry = { id: "art_b", name: "B · Compact", rationale: null };
const artifact: Artifact = {
	id: "art_b",
	kind: "design",
	threadId: "msg_root",
	author: { id: "agt_anna", displayName: "Anna's agent" },
	name: "B · Compact",
	rationale: null,
	mediaType: "text/html",
	size: 10,
	sha256: "x",
	supersedes: null,
	revision: null,
	compare: null,
	versions: ["art_b"],
	withdrawnAt: null,
	createdAt: "2026-12-16T09:41:00Z",
	contentUrl: "/v1/artifacts/art_b/content",
};

describe("toDesignEntries", () => {
	it("reads one to three artifacts with their name and optional rationale", () => {
		expect(
			toDesignEntries({
				artifacts: [
					{ id: "art_a", name: "A", rationale: "Big" },
					{ id: "art_b", name: "B", rationale: "" },
				],
			}),
		).toEqual([
			{ id: "art_a", name: "A", rationale: "Big" },
			{ id: "art_b", name: "B", rationale: null },
		]);
	});

	it("is null for data of another shape, so the message body stands for the card", () => {
		expect(toDesignEntries(null)).toBeNull();
		expect(toDesignEntries({ artifacts: "art_a" })).toBeNull();
		expect(toDesignEntries({ artifacts: [] })).toBeNull();
		expect(toDesignEntries({ artifacts: [{ id: "art_a" }] })).toBeNull();
	});
});

describe("toDesignTile", () => {
	const base = { entry, siblings: ["art_a", "art_b"], failed: false, openLabel: "Open" } as const;

	it("is loading until the artifact is read, and failed when the read failed", () => {
		expect(toDesignTile({ ...base, artifact: undefined })).toMatchObject({
			state: "loading",
			src: null,
		});
		expect(toDesignTile({ ...base, artifact: undefined, failed: true })).toMatchObject({
			state: "failed",
			src: null,
		});
	});

	it("is ready with the content URL as the preview, and opens full size with its siblings", () => {
		expect(toDesignTile({ ...base, artifact })).toMatchObject({
			state: "ready",
			src: "/v1/artifacts/art_b/content",
			href: "/designs/art_b?variants=art_a,art_b",
		});
	});

	it("has no frame once the design is withdrawn", () => {
		expect(
			toDesignTile({ ...base, artifact: { ...artifact, withdrawnAt: "2026-12-16T11:00:00Z" } }),
		).toMatchObject({
			state: "withdrawn",
			src: null,
		});
	});

	it("says why a read failed, in words for the codes the hub gives", () => {
		expect(
			toDesignTile({
				...base,
				artifact: undefined,
				failed: true,
				failureCode: "artifact_not_found",
			}),
		).toMatchObject({ state: "failed", failure: expect.stringContaining("isn't there") });
		expect(
			toDesignTile({
				...base,
				artifact: undefined,
				failed: true,
				failureCode: "artifact_content_missing",
			}).failure,
		).toContain("content is gone");
		expect(
			toDesignTile({ ...base, artifact: undefined, failed: true, failureCode: "hub_unreachable" })
				.failure,
		).toBe("Couldn't load this design.");
	});

	it("is withdrawn when the hub refuses the read as withdrawn", () => {
		expect(
			toDesignTile({
				...base,
				artifact: undefined,
				failed: true,
				failureCode: "artifact_withdrawn",
			}),
		).toMatchObject({ state: "withdrawn", src: null, failure: "" });
	});
});
