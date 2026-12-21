import { describe, expect, it } from "vitest";
import { eventsReceived, type HubEvent } from "@/core/store/events";
import { signedOut } from "@/core/store/session";
import type { Artifact } from "../../types/design.types";
import {
	artifactReadFailed,
	artifactsLoaded,
	designsReducer,
	selectArtifactFailures,
	selectArtifacts,
} from "../designs.slice";

const art = (extra: Partial<Artifact> = {}): Artifact => ({
	id: "art_a",
	kind: "design",
	threadId: "msg_root",
	author: { id: "agt_anna", displayName: "Anna's agent" },
	name: "A",
	rationale: null,
	mediaType: "text/html",
	size: 1,
	sha256: "x",
	supersedes: null,
	revision: null,
	compare: null,
	versions: ["art_a"],
	withdrawnAt: null,
	createdAt: "2026-12-16T09:41:00Z",
	contentUrl: "/v1/artifacts/art_a/content",
	...extra,
});

function event<T extends "artifact.withdrawn" | "artifact.posted">(
	type: T,
	payload: Record<string, unknown>,
): HubEvent {
	return {
		seq: 1,
		id: "evt_1",
		type,
		occurred_at: "2026-12-16T11:00:00Z",
		actor: { type: "agent", id: "agt_anna", handle: "anna/agent", display_name: "Anna's agent" },
		subject: "thread:msg_root",
		payload,
	} as unknown as HubEvent;
}

const posted = (id: string, supersedes?: string) =>
	event("artifact.posted", {
		artifact_id: id,
		kind: "design",
		thread_id: "msg_root",
		name: "A",
		media_type: "text/html",
		size: 1,
		sha256: "y",
		...(supersedes ? { supersedes } : {}),
	});

describe("designs slice", () => {
	it("keeps every member of a chain a read gave, with its commit (#849)", () => {
		const chain = ["art_a", "art_b"];
		const state = designsReducer(
			undefined,
			artifactsLoaded([
				art({ id: "art_b", versions: chain, revision: "bbbbbbb" }),
				art({ id: "art_a", versions: chain, revision: "aaaaaaa" }),
			]),
		);
		expect(Object.keys(selectArtifacts({ designs: state }))).toEqual(["art_b", "art_a"]);
		expect(selectArtifacts({ designs: state }).art_a?.revision).toBe("aaaaaaa");
	});

	it("keeps the artifacts it read, by id", () => {
		const state = designsReducer(undefined, artifactsLoaded([art()]));
		expect(selectArtifacts({ designs: state }).art_a?.name).toBe("A");
	});

	it("takes a read that found the design withdrawn, and never un-withdraws it", () => {
		let state = designsReducer(undefined, artifactsLoaded([art()]));
		state = designsReducer(state, artifactsLoaded([art({ withdrawnAt: "2026-12-16T11:00:00Z" })]));
		expect(state.byId.art_a?.withdrawnAt).not.toBeNull();
		state = designsReducer(state, artifactsLoaded([art()]));
		expect(state.byId.art_a?.withdrawnAt).not.toBeNull();
	});

	it("keeps why a read was refused, until a read works", () => {
		let state = designsReducer(
			undefined,
			artifactReadFailed({ id: "art_a", code: "artifact_not_found" }),
		);
		expect(selectArtifactFailures({ designs: state })).toEqual({ art_a: "artifact_not_found" });
		state = designsReducer(state, artifactsLoaded([art()]));
		expect(state.failures).toEqual({});
	});

	describe("artifact.withdrawn", () => {
		it("withdraws a known artifact, at the event's time", () => {
			let state = designsReducer(undefined, artifactsLoaded([art()]));
			state = designsReducer(
				state,
				eventsReceived([
					event("artifact.withdrawn", { artifact_id: "art_a", thread_id: "msg_root", sha256: "x" }),
				]),
			);
			expect(state.byId.art_a?.withdrawnAt).toBe("2026-12-16T11:00:00Z");
		});

		it("ignores an artifact it never read", () => {
			const state = designsReducer(
				undefined,
				eventsReceived([
					event("artifact.withdrawn", { artifact_id: "art_z", thread_id: "msg_root", sha256: "x" }),
				]),
			);
			expect(state.byId).toEqual({});
		});
	});

	describe("artifact.posted", () => {
		it("adds a new version to the chain of every version we know", () => {
			let state = designsReducer(
				undefined,
				artifactsLoaded([art({ versions: ["art_a", "art_b"] })]),
			);
			state = designsReducer(
				state,
				artifactsLoaded([art({ id: "art_b", supersedes: "art_a", versions: ["art_a", "art_b"] })]),
			);
			state = designsReducer(state, eventsReceived([posted("art_c", "art_b")]));
			expect(state.byId.art_a?.versions).toEqual(["art_a", "art_b", "art_c"]);
			expect(state.byId.art_b?.versions).toEqual(["art_a", "art_b", "art_c"]);
			// Seen twice, or read before the event: nothing changes.
			expect(designsReducer(state, eventsReceived([posted("art_c", "art_b")]))).toEqual(state);
		});

		it("ignores designs that are not a version of one we know", () => {
			const state = designsReducer(
				undefined,
				eventsReceived([posted("art_x"), posted("art_y", "art_nope")]),
			);
			expect(state.byId).toEqual({});
		});

		it("never shortens a chain: an older read does not undo a version an event added", () => {
			let state = designsReducer(undefined, artifactsLoaded([art()]));
			state = designsReducer(state, eventsReceived([posted("art_b", "art_a")]));
			state = designsReducer(state, artifactsLoaded([art()]));
			expect(state.byId.art_a?.versions).toEqual(["art_a", "art_b"]);
		});
	});

	it("forgets everything on sign-out", () => {
		const state = designsReducer(designsReducer(undefined, artifactsLoaded([art()])), signedOut());
		expect(state).toEqual({ byId: {}, failures: {} });
	});
});
