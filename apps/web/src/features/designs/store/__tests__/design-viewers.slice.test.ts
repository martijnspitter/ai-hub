import { describe, expect, it } from "vitest";
import { signedOut } from "@/core/store/session";
import { viewScopeEnded } from "@/core/store/view-scope";
import { initialDesignViewer } from "../../types/design.types";
import {
	designViewerChanged,
	designViewersReducer,
	selectDesignViewer,
} from "../design-viewers.slice";

const viewerOf = (state: ReturnType<typeof designViewersReducer>, scope: string) =>
	selectDesignViewer({ designViewers: state }, scope);

describe("design viewers slice", () => {
	it("starts at full width, not comparing", () => {
		expect(viewerOf(designViewersReducer(undefined, { type: "init" }), "v1")).toEqual(
			initialDesignViewer,
		);
	});

	it("keeps what is chosen per view scope and merges changes", () => {
		let state = designViewersReducer(
			undefined,
			designViewerChanged({ scope: "v1", change: { width: "phone" } }),
		);
		state = designViewersReducer(
			state,
			designViewerChanged({ scope: "v1", change: { compare: true } }),
		);
		expect(viewerOf(state, "v1")).toEqual({ width: "phone", compare: true });
		expect(viewerOf(state, "v2")).toEqual(initialDesignViewer);
	});

	it("forgets a view when its scope ends, and all of them on sign-out", () => {
		let state = designViewersReducer(
			undefined,
			designViewerChanged({ scope: "v1", change: { width: "tablet" } }),
		);
		state = designViewersReducer(
			state,
			designViewerChanged({ scope: "v2", change: { width: "phone" } }),
		);
		state = designViewersReducer(state, viewScopeEnded("v1"));
		expect(viewerOf(state, "v1")).toEqual(initialDesignViewer);
		expect(viewerOf(state, "v2").width).toBe("phone");
		expect(viewerOf(designViewersReducer(state, signedOut()), "v2")).toEqual(initialDesignViewer);
	});
});
