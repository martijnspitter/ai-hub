import { describe, expect, it } from "vitest";
import { contextOf, emptyActionContext } from "@/core/actions/action";
import { SetChannelNotifyCommand } from "../../commands/set-channel-notify.command";
import { SetThreadNotifyCommand } from "../../commands/set-thread-notify.command";
import { notifyActions } from "../notify.action";

const find = (id: string) => {
	const found = notifyActions.find((action) => action.id === id);
	if (!found) {
		throw new Error(id);
	}
	return found;
};

describe("muting and following (#295)", () => {
	it("m mutes a thread, and mutes a muted one no more: it is normal again", () => {
		const mute = find("thread.toggleMute");
		expect(mute.command(contextOf({ threadId: "msg_1", threadNotify: "normal" }))).toEqual(
			SetThreadNotifyCommand({ threadId: "msg_1", mode: "muted" }),
		);
		expect(mute.command(contextOf({ threadId: "msg_1", threadNotify: "following" }))).toEqual(
			SetThreadNotifyCommand({ threadId: "msg_1", mode: "muted" }),
		);
		expect(mute.command(contextOf({ threadId: "msg_1", threadNotify: "muted" }))).toEqual(
			SetThreadNotifyCommand({ threadId: "msg_1", mode: "normal" }),
		);
		expect(mute.command(emptyActionContext)).toBeNull();
	});

	it("f follows a thread and unfollows a followed one", () => {
		const follow = find("thread.toggleFollow");
		expect(follow.command(contextOf({ threadId: "msg_1", threadNotify: "muted" }))).toEqual(
			SetThreadNotifyCommand({ threadId: "msg_1", mode: "following" }),
		);
		expect(follow.command(contextOf({ threadId: "msg_1", threadNotify: "following" }))).toEqual(
			SetThreadNotifyCommand({ threadId: "msg_1", mode: "normal" }),
		);
	});

	it("mutes and follows a channel the same way", () => {
		expect(
			find("channel.toggleMute").command(
				contextOf({ channelId: "spc_1", channelNotify: "normal" }),
			),
		).toEqual(SetChannelNotifyCommand({ channelId: "spc_1", mode: "muted" }));
		expect(
			find("channel.toggleMute").command(contextOf({ channelId: "spc_1", channelNotify: "muted" })),
		).toEqual(SetChannelNotifyCommand({ channelId: "spc_1", mode: "normal" }));
		expect(
			find("channel.toggleFollow").command(
				contextOf({ channelId: "spc_1", channelNotify: "normal" }),
			),
		).toEqual(SetChannelNotifyCommand({ channelId: "spc_1", mode: "following" }));
		expect(find("channel.toggleFollow").command(emptyActionContext)).toBeNull();
	});
});
