import { describe, expect, it } from "vitest";
import { type VersionChange, versionChange } from "../version-change.mapper";

const v = (version: string, api_version: string) => ({ version, api_version });

describe("versionChange", () => {
	it.each<[string, ReturnType<typeof v>, ReturnType<typeof v>, VersionChange]>([
		["the same build", v("0.1.0", "0.1.0"), v("0.1.0", "0.1.0"), "none"],
		["a new release, same API", v("0.1.0", "0.1.0"), v("0.1.1", "0.1.0"), "newer"],
		["a dev build with the same API", v("dev", "0.3.0"), v("0.3.0", "0.3.0"), "newer"],
		["an API patch (pre-1.0)", v("0.1.0", "0.3.0"), v("0.2.0", "0.3.2"), "newer"],
		["the next API minor (pre-1.0)", v("0.1.0", "0.2.0"), v("0.2.0", "0.3.0"), "newer"],
		["two API minors ahead (pre-1.0)", v("0.1.0", "0.1.0"), v("0.3.0", "0.3.0"), "incompatible"],
		[
			"a rollback to an older API (pre-1.0)",
			v("0.3.0", "0.3.0"),
			v("0.2.0", "0.2.0"),
			"incompatible",
		],
		["a new minor after 1.0", v("1.0.0", "1.0.0"), v("1.1.0", "1.4.0"), "newer"],
		["the next major", v("1.2.0", "1.2.0"), v("2.0.0", "2.0.0"), "newer"],
		["two majors ahead", v("1.2.0", "1.2.0"), v("3.0.0", "3.0.0"), "incompatible"],
		["1.0 after 0.x", v("0.9.0", "0.9.0"), v("1.0.0", "1.0.0"), "newer"],
		["a page ahead of the server", v("2.0.0", "2.0.0"), v("1.9.0", "1.9.0"), "incompatible"],
		["an API version we can't read", v("0.1.0", "0.1.0"), v("0.2.0", "nightly"), "incompatible"],
	])("%s", (_name, loaded, current, expected) => {
		expect(versionChange(loaded, current)).toBe(expected);
	});
});
