import { translate } from "@/core/i18n/translate";
import type { InboxItemKind } from "@/features/inbox";
import type { PushTexts } from "../types/notifications.types";

/**
 * The words of a push notification, one per kind of inbox item, for the service worker (`public/push-sw.js`). A push
 * carries no message content and no names (push services are third parties), so these say what happened, not who.
 */
export function toPushTexts(): PushTexts {
	const kinds: Record<InboxItemKind, string> = {
		mention: translate("push.kind.mention"),
		dm: translate("push.kind.dm"),
		reply: translate("push.kind.reply"),
		ask: translate("push.kind.ask"),
		follow: translate("push.kind.follow"),
		confused: translate("push.kind.confused"),
		scheduled_message_failed: translate("push.kind.scheduled_message_failed"),
	};
	return { title: translate("app.name"), kinds, fallback: translate("push.kind.other") };
}
