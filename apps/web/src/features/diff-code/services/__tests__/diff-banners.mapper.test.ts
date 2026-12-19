import { describe, expect, it } from "vitest";
import { toNewerVersionBanner, toOmittedBanner } from "../diff-banners.mapper";

const hrefOf = (id: string) => `/d/${id}`;

describe("toNewerVersionBanner (#445)", () => {
	const chain = ["art_1", "art_2", "art_3"];

	it("offers the newest version while the one on screen isn't it", () => {
		expect(toNewerVersionBanner(chain, "art_1", hrefOf)).toEqual({
			text: "A newer version of this diff is here: v3.",
			linkLabel: "Open v3",
			href: "/d/art_3",
		});
		expect(toNewerVersionBanner(chain, "art_2", hrefOf)?.href).toBe("/d/art_3");
	});

	it("says nothing on the newest, with one version, or for a diff the chain doesn't list", () => {
		expect(toNewerVersionBanner(chain, "art_3", hrefOf)).toBeNull();
		expect(toNewerVersionBanner(["art_1"], "art_1", hrefOf)).toBeNull();
		expect(toNewerVersionBanner(chain, "art_9", hrefOf)).toBeNull();
		expect(toNewerVersionBanner([], "art_1", hrefOf)).toBeNull();
	});
});

describe("toOmittedBanner (#445)", () => {
	it("says how many files are not listed, with where to see them", () => {
		expect(
			toOmittedBanner({ files: 20, url: "https://github.com/acme/web-app/pull/812/files" }),
		).toEqual({
			text: "20 more files are not listed here.",
			linkLabel: "See them on GitHub",
			href: "https://github.com/acme/web-app/pull/812/files",
		});
		expect(toOmittedBanner(null)).toBeNull();
	});
});
