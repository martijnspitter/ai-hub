import { describe, expect, it } from "vitest";
import type { ThreadSummary } from "@/features/channels";
import { type SidebarSpace, toSidebarRows } from "../sidebar-rows.mapper";

const space = (spaceId: string, name: string, unfolded = false): SidebarSpace => ({
	spaceId,
	name,
	notifyMode: "normal",
	unfolded,
});
const summary = (id: string) => ({ id }) as ThreadSummary;

const direct = [space("cnv_1", "")];
const channels = [space("spc_dev", "dev", true), space("spc_ops", "ops")];
const threads = { spc_dev: [summary("msg_1"), summary("msg_2")] };

describe("toSidebarRows (#553)", () => {
	it("lists the direct conversations, then each channel followed by its unfolded threads", () => {
		expect(toSidebarRows(direct, channels, threads, []).map((row) => row.id)).toEqual([
			"cnv_1",
			"spc_dev",
			"msg_1",
			"msg_2",
			"spc_ops",
		]);
	});

	it("a channel row carries the channel's own actions and where ↵ goes", () => {
		const rows = toSidebarRows(direct, channels, threads, []);
		expect(rows.find((row) => row.id === "spc_dev")).toEqual({
			id: "spc_dev",
			openPath: "/channels/dev",
			itemContexts: ["channel"],
			itemData: { channelId: "spc_dev", channelNotify: "normal" },
		});
		expect(rows.find((row) => row.id === "msg_2")?.openPath).toBe("/channels/dev/threads/msg_2");
	});

	it("a folded section has no rows", () => {
		expect(toSidebarRows(direct, channels, threads, ["channels"]).map((row) => row.id)).toEqual([
			"cnv_1",
		]);
		expect(toSidebarRows(direct, channels, threads, ["direct"]).map((row) => row.id)).toEqual([
			"spc_dev",
			"msg_1",
			"msg_2",
			"spc_ops",
		]);
	});
});
