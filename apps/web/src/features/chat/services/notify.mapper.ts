import { translate } from "@/core/i18n/translate";
import type { NotifyMode } from "@/features/channels";
import { formatBinding } from "@/shared/lib/chord";
import { isMacPlatform } from "@/shared/lib/platform";
import type { NotifyViewModel } from "../types/notify.types";

/**
 * The mute and follow menu of `name` (a channel's "#dev" or "this thread"): muting a muted target and following a
 * followed one undo themselves, so the entries say "Unmute" and "Unfollow" then. `keys` are the toggles' bindings.
 */
export function toNotifyViewModel(
	mode: NotifyMode | undefined,
	name: string,
	keys: { readonly mute: string; readonly follow: string } | null,
): NotifyViewModel {
	const current = mode ?? "normal";
	const mac = isMacPlatform();
	return {
		mode: current,
		triggerLabel: translate("notify.trigger", {
			name,
			mode: translate(`notify.mode.${current}`),
		}),
		hint: translate(`notify.hint.${current}`),
		muteLabel: translate(current === "muted" ? "notify.unmute" : "notify.mute", { name }),
		followLabel: translate(current === "following" ? "notify.unfollow" : "notify.follow", {
			name,
		}),
		muteKeys: keys ? formatBinding(keys.mute, mac) : [],
		followKeys: keys ? formatBinding(keys.follow, mac) : [],
	};
}
