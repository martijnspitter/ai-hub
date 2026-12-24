import { describe, expect, it } from "vitest";
import { contextOf } from "@/core/actions/action";
import { channelBrowseActions } from "../channel-browse.action";

describe("channel.browse", () => {
	const browse = channelBrowseActions.find((action) => action.id === "channel.browse");
	it("opens the command centre in the channels view, on g c", () => {
		expect(browse?.command(contextOf({}))).toMatchObject({
			type: "open_command_view",
			payload: { view: "chat.channels" },
		});
		expect(browse?.keybinding).toBe("g c");
	});
});
