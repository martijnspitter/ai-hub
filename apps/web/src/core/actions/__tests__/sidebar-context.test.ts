import { describe, expect, it } from "vitest";
import { toSidebarContext } from "../sidebar-context";

const ids = ["cnv_1", "spc_dev", "msg_1"];

describe("toSidebarContext (#553)", () => {
	it("publishes nothing while no row is selected", () => {
		expect(toSidebarContext({ scope: "s", ids, selectedId: null })).toEqual({
			contexts: [],
			data: {},
		});
		expect(toSidebarContext({ scope: "s", ids, selectedId: "gone" })).toEqual({
			contexts: [],
			data: {},
		});
	});

	it("publishes the rows, the selected one and where ↵ goes, with the row's own contexts and values", () => {
		expect(
			toSidebarContext({
				scope: "s",
				ids,
				selectedId: "spc_dev",
				openPath: "/channels/dev",
				itemContexts: ["channel"],
				itemData: { channelId: "spc_dev" },
			}),
		).toEqual({
			contexts: ["sidebar-row", "channel"],
			data: {
				sidebarScope: "s",
				sidebarIds: "cnv_1,spc_dev,msg_1",
				selectedId: "spc_dev",
				openPath: "/channels/dev",
				channelId: "spc_dev",
			},
		});
	});
});
