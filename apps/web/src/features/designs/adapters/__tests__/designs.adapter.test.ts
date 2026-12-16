import { describe, expect, it } from "vitest";
import { contentUrlOf, createDesignsAdapter, toArtifact } from "../designs.adapter";

type ApiArtifact = Parameters<typeof toArtifact>[0];

const author: ApiArtifact["author"] = {
	type: "agent",
	id: "agt_anna",
	handle: "anna/agent",
	display_name: "Anna's agent",
};

function apiArtifact(id: string, extra: Partial<ApiArtifact> = {}): ApiArtifact {
	return {
		id,
		kind: "design",
		thread_id: "msg_root",
		author,
		name: "B · Compact",
		media_type: "text/html",
		size: 2048,
		sha256: "abc",
		withdrawn: false,
		created_at: "2026-12-16T09:41:00Z",
		...extra,
	};
}

describe("toArtifact", () => {
	it("maps the API's artifact: the actor, the optional fields as null, and the content URL", () => {
		expect(toArtifact(apiArtifact("art_b"), ["art_b"])).toEqual({
			id: "art_b",
			kind: "design",
			threadId: "msg_root",
			author: { id: "agt_anna", displayName: "Anna's agent" },
			name: "B · Compact",
			rationale: null,
			mediaType: "text/html",
			size: 2048,
			sha256: "abc",
			supersedes: null,
			versions: ["art_b"],
			withdrawnAt: null,
			createdAt: "2026-12-16T09:41:00Z",
			contentUrl: "/v1/artifacts/art_b/content",
		});
	});

	it("keeps rationale, supersedes and the chain", () => {
		expect(
			toArtifact(apiArtifact("art_b2", { rationale: "Dense", supersedes: "art_b1" }), [
				"art_b1",
				"art_b2",
			]),
		).toMatchObject({ rationale: "Dense", supersedes: "art_b1", versions: ["art_b1", "art_b2"] });
	});

	it("turns `withdrawn` into the time it happened", () => {
		expect(
			toArtifact(apiArtifact("a", { withdrawn: true, withdrawn_at: "2026-12-16T11:00:00Z" }), ["a"])
				.withdrawnAt,
		).toBe("2026-12-16T11:00:00Z");
		expect(toArtifact(apiArtifact("a", { withdrawn: true }), ["a"]).withdrawnAt).not.toBeNull();
	});
});

describe("contentUrlOf", () => {
	it("is the hub's content path, with the id escaped", () => {
		expect(contentUrlOf("art_a")).toBe("/v1/artifacts/art_a/content");
		expect(contentUrlOf("a/b")).toBe("/v1/artifacts/a%2Fb/content");
	});
});

describe("the designs adapter", () => {
	it("reads get_artifact and lists the chain's ids, oldest first", async () => {
		const calls: unknown[] = [];
		const client = {
			GET: async (path: string, init: unknown) => {
				calls.push([path, init]);
				return {
					data: {
						artifact: apiArtifact("art_b2", { supersedes: "art_b1" }),
						versions: [apiArtifact("art_b1"), apiArtifact("art_b2")],
					},
					response: new Response(null, { status: 200 }),
				};
			},
		} as unknown as Parameters<typeof createDesignsAdapter>[0];
		const artifact = await createDesignsAdapter(client).get("art_b2");
		expect(artifact.versions).toEqual(["art_b1", "art_b2"]);
		expect(calls).toEqual([
			["/artifacts/{artifact_id}", { params: { path: { artifact_id: "art_b2" } } }],
		]);
	});
});
