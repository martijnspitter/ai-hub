import { describe, expect, it } from "vitest";
import { contextOf, emptyActionContext } from "@/core/actions/action";
import { withThenOpen } from "@/core/commands/then-open";
import { CreateChannelCommand } from "../../commands/create-channel.command";
import { JoinChannelCommand } from "../../commands/join-channel.command";
import { SetChannelRepoCommand } from "../../commands/set-channel-repo.command";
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
			withThenOpen(JoinChannelCommand({ channel: "dev" })),
		);
		expect(byId("channel.create")?.command(contextOf({ name: "ops", open: "true" }))).toEqual(
			withThenOpen(CreateChannelCommand({ name: "ops", topic: "" })),
		);
	});
	it("channel.setRepo sets the channel's repo, and clears it with an empty one", () => {
		expect(
			byId("channel.setRepo")?.command(
				contextOf({ channelId: "spc_1", repo: "github.com/acme/web-app" }),
			),
		).toEqual(SetChannelRepoCommand({ channelId: "spc_1", repo: "github.com/acme/web-app" }));
		expect(byId("channel.setRepo")?.command(contextOf({ channelId: "spc_1", repo: "" }))).toEqual(
			SetChannelRepoCommand({ channelId: "spc_1", repo: "" }),
		);
		expect(byId("channel.setRepo")?.command(contextOf({ channelId: "spc_1" }))).toBeNull();
	});
});
