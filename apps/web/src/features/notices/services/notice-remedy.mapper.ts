import { translate } from "@/core/i18n/translate";

/** What a notice offers to do: a label for the action `actionId` runs with `data`. */
interface NoticeAction {
	readonly label: string;
	readonly actionId: string;
	readonly data: Readonly<Record<string, string>>;
}

/**
 * The one thing to do about a failure, by its problem code: where it is fixed. No GitHub connection (#445, "View diff"
 * on a pull request) leads to Settings → Connections; the hub's hint says an admin connects GitHub, and the page is the
 * admin's (a member who follows it lands where Settings leads them instead).
 */
export function remedyOf(code: string): NoticeAction | null {
	if (code === "github_not_connected") {
		return {
			label: translate("notices.openConnections"),
			actionId: "settings.connections",
			data: {},
		};
	}
	return null;
}
