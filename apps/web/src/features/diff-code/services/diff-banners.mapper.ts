import { translate } from "@/core/i18n/translate";
import type { DiffBannerViewModel } from "../types/diff-code.types";
import type { DiffDocument } from "../types/diff-document.types";

/**
 * A push adds a version (#445): while the chain has a version after the one on screen, the view offers it. The chain
 * grows with `artifact.posted`, so this appears live, with no polling; the person decides to move (a link, never a jump).
 * `hrefOf` is where a version of the chain opens.
 */
export function toNewerVersionBanner(
	versions: readonly string[],
	current: string,
	hrefOf: (id: string) => string,
): DiffBannerViewModel | null {
	const newest = versions.at(-1);
	if (newest === undefined || newest === current || !versions.includes(current)) {
		return null;
	}
	const number = String(versions.length);
	return {
		text: translate("diffCode.newer", { number }),
		linkLabel: translate("diffCode.newer.open", { number }),
		href: hrefOf(newest),
	};
}

/** The files a pull request has that the diff doesn't list (over the 500 it holds): how many, and where to see them. */
export function toOmittedBanner(omitted: DiffDocument["omitted"]): DiffBannerViewModel | null {
	return omitted
		? {
				text: translate("diffCode.omitted", { count: String(omitted.files) }),
				linkLabel: translate("diffCode.omitted.link"),
				href: omitted.url,
			}
		: null;
}
