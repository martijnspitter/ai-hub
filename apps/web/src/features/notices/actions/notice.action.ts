import { defineAction } from "@/core/actions/action";
import { DismissNoticeCommand } from "../commands/dismiss-notice.command";

/** `notice.dismiss` closes a notice (`noticeId`). */
export const noticeActions = [
	defineAction({
		id: "notice.dismiss",
		group: "app",
		label: "actions.notice.dismiss",
		where: "global",
		command: ({ data }) =>
			data.noticeId ? DismissNoticeCommand({ noticeId: data.noticeId }) : null,
	}),
];
