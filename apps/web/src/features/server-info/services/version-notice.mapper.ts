import { translate } from "@/core/i18n/translate";
import type { ServerInfo } from "../types/server-info.types";
import { type VersionChange, versionChange } from "./version-change.mapper";

export type VersionNoticeViewModel =
	| { readonly kind: "none" }
	| {
			readonly kind: "newer" | "incompatible";
			readonly title: string;
			readonly description: string;
			readonly reloadLabel: string;
	  };

/** What the person is told about a hub that runs another version than the page: nothing, a toast or a blocking notice. */
export function toVersionNoticeViewModel(
	loaded: ServerInfo | null,
	current: ServerInfo | null,
): VersionNoticeViewModel {
	const change: VersionChange = loaded && current ? versionChange(loaded, current) : "none";
	if (change === "none") {
		return { kind: "none" };
	}
	return {
		kind: change,
		title: translate(change === "newer" ? "versionNotice.newer" : "versionNotice.incompatible"),
		description: translate(
			change === "newer" ? "versionNotice.newer.hint" : "versionNotice.incompatible.hint",
		),
		reloadLabel: translate("versionNotice.reload"),
	};
}
