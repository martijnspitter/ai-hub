import { describe, expect, it } from "vitest";
import { contextOf, emptyActionContext } from "@/core/actions/action";
import { ShowChannelThreadsCommand } from "@/core/commands/ui-prefs.command";
import { channelThreadsActions } from "../channel-threads.action";

const byId = (id: string) => channelThreadsActions.find((action) => action.id === id);

describe("channel threads actions (#553)", () => {
	it("channel.showThreads (→) unfolds the channel in the context", () => {
		const show = byId("channel.showThreads");
		expect(show?.keybinding).toBe("arrowright");
		expect(show?.where).toBe("channel");
		expect(show?.command(contextOf({ channelId: "spc_dev" }))).toEqual(
			ShowChannelThreadsCommand({ channelId: "spc_dev", unfolded: true }),
		);
		expect(show?.command(contextOf({ channelId: "spc_dev", foldKey: "starred:spc_dev" }))).toEqual(
			ShowChannelThreadsCommand({ channelId: "starred:spc_dev", unfolded: true }),
		);
		expect(show?.command(emptyActionContext)).toBeNull();
	});

	it("channel.hideThreads (←) folds it", () => {
		const hide = byId("channel.hideThreads");
		expect(hide?.keybinding).toBe("arrowleft");
		expect(hide?.command(contextOf({ channelId: "spc_dev" }))).toEqual(
			ShowChannelThreadsCommand({ channelId: "spc_dev", unfolded: false }),
		);
		expect(hide?.command(emptyActionContext)).toBeNull();
	});
});
