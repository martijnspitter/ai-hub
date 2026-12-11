import { describe, expect, it } from "vitest";
import { contextOf, emptyActionContext } from "@/core/actions/action";
import { SetChannelStarCommand } from "../../commands/set-channel-star.command";
import { SetDirectConversationStarCommand } from "../../commands/set-direct-conversation-star.command";
import { starActions } from "../star.action";

const toggle = starActions.find((action) => action.id === "sidebar.toggleStar");

describe("sidebar.toggleStar (#663)", () => {
	it("stars a channel that is not starred, and takes the star off one that is", () => {
		const channel = { spaceId: "spc_dev", spaceKind: "channel" };

		expect(toggle?.command(contextOf({ ...channel, starred: "false" }))).toEqual(
			SetChannelStarCommand({ spaceId: "spc_dev", starred: true }),
		);
		expect(toggle?.command(contextOf({ ...channel, starred: "true" }))).toEqual(
			SetChannelStarCommand({ spaceId: "spc_dev", starred: false }),
		);
	});

	it("sets a direct conversation's star with its own command", () => {
		const direct = { spaceId: "spc_dm_1", spaceKind: "direct", starred: "false" };

		expect(toggle?.command(contextOf(direct))).toEqual(
			SetDirectConversationStarCommand({ spaceId: "spc_dm_1", starred: true }),
		);
	});

	it("does nothing without a space", () => {
		expect(toggle?.command(emptyActionContext)).toBeNull();
	});
});
