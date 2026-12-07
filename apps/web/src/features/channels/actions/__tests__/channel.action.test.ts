import { describe, expect, it } from "vitest";
import { contextOf, emptyActionContext } from "@/core/actions/action";
import { CreateChannelCommand } from "../../commands/create-channel.command";
import { JoinChannelCommand } from "../../commands/join-channel.command";
import { channelActions } from "../channel.action";

const byId = (id: string) => channelActions.find((action) => action.id === id);

describe("channel actions", () => {
	it("channel.join joins the channel in the context", () => {
		expect(byId("channel.join")?.command(contextOf({ channel: "dev" }))).toEqual(
			JoinChannelCommand({ channel: "dev" }),
		);
		expect(byId("channel.join")?.command(emptyActionContext)).toBeNull();
	});
	it("channel.create creates a channel with its topic", () => {
		expect(
			byId("channel.create")?.command(contextOf({ name: "ops", topic: "Running it" })),
		).toEqual(CreateChannelCommand({ name: "ops", topic: "Running it" }));
		expect(byId("channel.create")?.command(contextOf({ name: "ops" }))).toEqual(
			CreateChannelCommand({ name: "ops", topic: "" }),
		);
		expect(byId("channel.create")?.command(emptyActionContext)).toBeNull();
	});
	it("channel.join and channel.create open the channel when the data says so", () => {
		expect(byId("channel.join")?.command(contextOf({ channel: "dev", open: "true" }))).toEqual(
			JoinChannelCommand({ channel: "dev", open: true }),
		);
		expect(byId("channel.create")?.command(contextOf({ name: "ops", open: "true" }))).toEqual(
			CreateChannelCommand({ name: "ops", topic: "", open: true }),
		);
	});
});
