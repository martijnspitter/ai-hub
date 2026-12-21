import { describe, expect, it } from "vitest";
import type { Artifact } from "../../types/design.types";
import { toDesignViewerViewModel, toViewerActionData } from "../design-viewer.mapper";

function artifact(id: string, extra: Partial<Artifact> = {}): Artifact {
	return {
		id,
		kind: "design",
		threadId: "msg_root",
		author: { id: "agt_anna", displayName: "Anna's agent" },
		name: id === "art_c" ? "C · Tabs" : "B · Compact",
		rationale: "Dense",
		mediaType: "text/html",
		size: 10,
		sha256: id,
		supersedes: null,
		revision: null,
		compare: null,
		versions: [id],
		withdrawnAt: null,
		createdAt: "2026-12-16T09:41:00Z",
		contentUrl: `/v1/artifacts/${id}/content`,
		...extra,
	};
}

const chain = ["art_b1", "art_b2", "art_b3"];
const artifacts: Record<string, Artifact> = {
	art_b1: artifact("art_b1", { versions: chain }),
	art_b2: artifact("art_b2", { versions: chain, supersedes: "art_b1" }),
	art_b3: artifact("art_b3", { versions: chain, supersedes: "art_b2" }),
	art_c: artifact("art_c"),
};
const input = {
	id: "art_b2",
	variantIds: [] as string[],
	artifacts,
	failed: false,
	viewer: { width: "desktop", compare: false } as const,
	mac: false,
};

describe("toDesignViewerViewModel", () => {
	it("is loading until the artifact is read, and failed when its read failed", () => {
		expect(toDesignViewerViewModel({ ...input, id: "art_x" }).state).toBe("loading");
		expect(toDesignViewerViewModel({ ...input, id: "art_x", failed: true }).state).toBe("failed");
	});

	it("says why the read failed, and shows a design the hub calls withdrawn as withdrawn", () => {
		const failed = { ...input, id: "art_x", failed: true };
		expect(
			toDesignViewerViewModel({ ...failed, failureCode: "artifact_not_found" }).failure,
		).toContain("isn't there");
		expect(
			toDesignViewerViewModel({ ...failed, failureCode: "artifact_content_missing" }).failure,
		).toContain("content is gone");
		expect(toDesignViewerViewModel({ ...failed, failureCode: "boom" }).failure).toBe(
			"Couldn't load this design.",
		);
		expect(toDesignViewerViewModel({ ...failed, failureCode: "artifact_withdrawn" })).toMatchObject(
			{
				state: "withdrawn",
				frames: [],
			},
		);
	});

	it("draws one frame at the preset's width, with the thread to go back to", () => {
		const view = toDesignViewerViewModel({ ...input, viewer: { width: "phone", compare: false } });
		expect(view).toMatchObject({
			state: "ready",
			title: "B · Compact",
			frameWidth: 390,
			threadHref: "/threads/msg_root",
			versionLabel: "Version 2 of 3",
		});
		expect(view.frames).toEqual([
			{ key: "art_b2", caption: "", title: "B · Compact", src: "/v1/artifacts/art_b2/content" },
		]);
		expect(view.widths.map((w) => [w.id, w.pressed])).toEqual([
			["phone", true],
			["tablet", false],
			["desktop", false],
		]);
		expect(toDesignViewerViewModel(input).frameWidth).toBeNull();
	});

	it("lists the versions with the current one marked, and the card's variants when there are several", () => {
		const view = toDesignViewerViewModel({ ...input, variantIds: ["art_b3", "art_c"] });
		expect(view.versions.map((v) => [v.label, v.current])).toEqual([
			["Version 1", false],
			["Version 2", true],
			["Version 3", false],
		]);
		expect(view.versions[0]?.href).toBe("/designs/art_b1?variants=art_b3,art_c");
		expect(view.variants.map((v) => [v.label, v.current])).toEqual([
			["B · Compact", true],
			["C · Tabs", false],
		]);
		expect(toDesignViewerViewModel({ ...input, variantIds: ["art_b3"] }).variants).toEqual([]);
	});

	it("compares the version with the one before it, oldest on the left", () => {
		const view = toDesignViewerViewModel({ ...input, viewer: { width: "desktop", compare: true } });
		expect(view.compare).toEqual({ available: true, on: true });
		expect(view.frames.map((f) => [f.key, f.caption])).toEqual([
			["art_b1", "Version 1"],
			["art_b2", "Version 2"],
		]);
	});

	it("compares the first version with the second, and has nothing to compare without another version", () => {
		const first = toDesignViewerViewModel({
			...input,
			id: "art_b1",
			viewer: { width: "desktop", compare: true },
		});
		expect(first.frames.map((f) => f.key)).toEqual(["art_b1", "art_b2"]);
		const single = toDesignViewerViewModel({
			...input,
			id: "art_c",
			viewer: { width: "desktop", compare: true },
		});
		expect(single.compare).toEqual({ available: false, on: false });
		expect(single.frames).toHaveLength(1);
		expect(single.versions).toEqual([]);
	});

	it("does not compare with a version that is not read yet, or was withdrawn", () => {
		const { art_b1: _unread, ...without } = artifacts;
		const viewer = { width: "desktop", compare: true } as const;
		expect(toDesignViewerViewModel({ ...input, artifacts: without, viewer }).compare.on).toBe(
			false,
		);
		const withdrawn = {
			...artifacts,
			art_b1: artifact("art_b1", { versions: chain, withdrawnAt: "2026-12-16T11:00:00Z" }),
		};
		expect(toDesignViewerViewModel({ ...input, artifacts: withdrawn, viewer }).compare.on).toBe(
			false,
		);
	});

	it("shows no frame for a withdrawn design", () => {
		const withdrawn = {
			...artifacts,
			art_c: artifact("art_c", { withdrawnAt: "2026-12-16T11:00:00Z" }),
		};
		const view = toDesignViewerViewModel({ ...input, id: "art_c", artifacts: withdrawn });
		expect(view.state).toBe("withdrawn");
		expect(view.frames).toEqual([]);
	});
});

describe("toViewerActionData", () => {
	it("publishes the neighbours of the current variant and version, empty at either end", () => {
		const view = toDesignViewerViewModel({ ...input, variantIds: ["art_b3", "art_c"] });
		expect(toViewerActionData(view, "v1")).toEqual({
			scope: "v1",
			threadHref: "/threads/msg_root",
			previousVariantHref: "",
			nextVariantHref: "/designs/art_c?variants=art_b3,art_c",
			olderVersionHref: "/designs/art_b1?variants=art_b3,art_c",
			newerVersionHref: "/designs/art_b3?variants=art_b3,art_c",
			canCompare: "true",
			comparing: "false",
		});
	});
});
