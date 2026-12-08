import { describe, expect, it } from "vitest";
import { drawerChanged, layoutReducer, viewportChanged } from "../layout.slice";
import { signedOut } from "../session";

const start = layoutReducer(undefined, { type: "init" });

describe("layout slice", () => {
	it("starts wide with the drawer closed", () => {
		expect(start).toEqual({ narrow: false, wide: false, drawerOpen: false });
	});
	it("opens the drawer only on a narrow viewport", () => {
		expect(layoutReducer(start, drawerChanged(true)).drawerOpen).toBe(false);
		const narrow = layoutReducer(start, viewportChanged({ narrow: true }));
		expect(layoutReducer(narrow, drawerChanged(true)).drawerOpen).toBe(true);
	});
	it("closes the drawer when the viewport widens or the session ends", () => {
		const open = layoutReducer(
			layoutReducer(start, viewportChanged({ narrow: true })),
			drawerChanged(true),
		);
		expect(layoutReducer(open, viewportChanged({ narrow: false }))).toEqual({
			narrow: false,
			wide: false,
			drawerOpen: false,
		});
		expect(layoutReducer(open, signedOut()).drawerOpen).toBe(false);
	});
});
