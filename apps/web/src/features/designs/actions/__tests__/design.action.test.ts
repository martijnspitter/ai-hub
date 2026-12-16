import { describe, expect, it } from "vitest";
import { contextOf } from "@/core/actions/action";
import { designActions } from "../design.action";

const action = (id: string) => {
	const found = designActions.find((candidate) => candidate.id === id);
	if (!found) {
		throw new Error(`no action ${id}`);
	}
	return found;
};

describe("the full-size view's actions", () => {
	it("all apply in the design viewer", () => {
		expect(designActions.map((a) => a.where)).toEqual(designActions.map(() => "design-viewer"));
	});

	it("choose a width preset of this view", () => {
		expect(action("design.widthPhone").command(contextOf({ scope: "v1" }))).toMatchObject({
			type: "change_design_viewer",
			payload: { scope: "v1", change: { width: "phone" } },
		});
		expect(action("design.widthTablet").command(contextOf({ scope: "v1" }))).toMatchObject({
			payload: { change: { width: "tablet" } },
		});
		expect(action("design.widthDesktop").command(contextOf({ scope: "v1" }))).toMatchObject({
			payload: { change: { width: "desktop" } },
		});
		expect(action("design.widthPhone").command(contextOf({}))).toBeNull();
	});

	it("compare toggles, and only where there is a version to compare with", () => {
		const compare = action("design.compare");
		expect(
			compare.command(contextOf({ scope: "v1", canCompare: "true", comparing: "false" })),
		).toMatchObject({ payload: { scope: "v1", change: { compare: true } } });
		expect(
			compare.command(contextOf({ scope: "v1", canCompare: "true", comparing: "true" })),
		).toMatchObject({ payload: { change: { compare: false } } });
		expect(compare.command(contextOf({ scope: "v1", canCompare: "false" }))).toBeNull();
	});

	it("step to the neighbouring variant or version, and do nothing at either end", () => {
		const data = {
			previousVariantHref: "/designs/art_a",
			nextVariantHref: "",
			olderVersionHref: "",
			newerVersionHref: "/designs/art_c",
		};
		expect(action("design.previousVariant").command(contextOf(data))).toMatchObject({
			type: "navigate",
			payload: { path: "/designs/art_a" },
		});
		expect(action("design.nextVariant").command(contextOf(data))).toBeNull();
		expect(action("design.olderVersion").command(contextOf(data))).toBeNull();
		expect(action("design.newerVersion").command(contextOf(data))).toMatchObject({
			payload: { path: "/designs/art_c" },
		});
	});

	it("go back to the thread", () => {
		expect(
			action("design.back").command(contextOf({ threadHref: "/threads/msg_root" })),
		).toMatchObject({
			payload: { path: "/threads/msg_root" },
		});
		expect(action("design.back").command(contextOf({}))).toBeNull();
	});
});
