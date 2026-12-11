import { defineAction } from "@/core/actions/action";
import { SetChannelNotifyCommand } from "../commands/set-channel-notify.command";
import { SetThreadNotifyCommand } from "../commands/set-thread-notify.command";

/**
 * Muting and following (#295, #355), for you only. A toggle chooses between two modes of one operation: muting a muted
 * channel or thread makes it normal again, and so does unfollowing. The open thread (`thread` context: `threadId`,
 * `threadNotify`) and a channel (`channelId`, `channelNotify`, published by its thread list and carried by the sidebar
 * row's menu) say where and what the mode is now. The hub decides what a mode means (asks and mentions are never muted).
 */
export const notifyActions = [
	defineAction({
		id: "thread.toggleMute",
		group: "thread",
		label: "actions.thread.toggleMute",
		where: "thread",
		keybinding: "m",
		command: ({ data }) =>
			data.threadId
				? SetThreadNotifyCommand({
						threadId: data.threadId,
						mode: data.threadNotify === "muted" ? "normal" : "muted",
					})
				: null,
	}),
	defineAction({
		id: "thread.toggleFollow",
		group: "thread",
		label: "actions.thread.toggleFollow",
		where: "thread",
		keybinding: "f",
		command: ({ data }) =>
			data.threadId
				? SetThreadNotifyCommand({
						threadId: data.threadId,
						mode: data.threadNotify === "following" ? "normal" : "following",
					})
				: null,
	}),
	defineAction({
		id: "channel.toggleMute",
		group: "channel",
		label: "actions.channel.toggleMute",
		where: "global",
		command: ({ data }) =>
			data.channelId
				? SetChannelNotifyCommand({
						channelId: data.channelId,
						mode: data.channelNotify === "muted" ? "normal" : "muted",
					})
				: null,
	}),
	defineAction({
		id: "channel.toggleFollow",
		group: "channel",
		label: "actions.channel.toggleFollow",
		where: "global",
		command: ({ data }) =>
			data.channelId
				? SetChannelNotifyCommand({
						channelId: data.channelId,
						mode: data.channelNotify === "following" ? "normal" : "following",
					})
				: null,
	}),
];
