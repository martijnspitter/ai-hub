import { describe, expect, it } from "vitest";
import type { ThreadSummary } from "@/features/channels";
import { type SidebarSpace, toSidebarRows } from "../sidebar-rows.mapper";

const space = (spaceId: string, name: string, unfolded = false, rowPrefix = ""): SidebarSpace => ({
	spaceId,
	rowKey: `${rowPrefix}${spaceId}`,
	rowPrefix,
	name,
	notifyMode: "normal",
	unfolded,
});
const summary = (id: string) => ({ id }) as ThreadSummary;

const direct = [space("cnv_1", "")];
const channels = [space("spc_dev", "dev", true), space("spc_ops", "ops")];
const starred = [
	space("spc_star", "star", true, "starred:"),
	space("cnv_star", "", false, "starred:"),
	space("spc_dev", "dev", false, "starred:"),
];
const threads = {
	spc_dev: [summary("msg_1"), summary("msg_2")],
	spc_star: [summary("msg_s")],
};

describe("toSidebarRows (#553)", () => {
	it("lists Starred, then the direct conversations, then each channel followed by its unfolded threads", () => {
		expect(toSidebarRows({ starred, direct, channels }, threads, []).map((row) => row.id)).toEqual([
			"starred:spc_star",
			"starred:msg_s",
			"starred:cnv_star",
			"starred:spc_dev",
			"cnv_1",
			"spc_dev",
			"msg_1",
			"msg_2",
			"spc_ops",
		]);
	});

	it("a channel row carries the channel's own actions and where ↵ goes", () => {
		const rows = toSidebarRows({ starred, direct, channels }, threads, []);
		expect(rows.find((row) => row.id === "spc_dev")).toEqual({
			id: "spc_dev",
			openPath: "/channels/dev",
			itemContexts: ["channel"],
			itemData: { channelId: "spc_dev", foldKey: "spc_dev", channelNotify: "normal" },
		});
		expect(rows.find((row) => row.id === "starred:spc_dev")?.itemData).toEqual({
			channelId: "spc_dev",
			foldKey: "starred:spc_dev",
			channelNotify: "normal",
		});
		expect(rows.find((row) => row.id === "msg_2")?.openPath).toBe("/channels/dev/threads/msg_2");
	});

	it("a folded section has no rows", () => {
		expect(
			toSidebarRows({ starred, direct, channels }, threads, ["channels"]).map((row) => row.id),
		).toEqual([
			"starred:spc_star",
			"starred:msg_s",
			"starred:cnv_star",
			"starred:spc_dev",
			"cnv_1",
		]);
		expect(
			toSidebarRows({ starred, direct, channels }, threads, ["direct", "starred"]).map(
				(row) => row.id,
			),
		).toEqual(["spc_dev", "msg_1", "msg_2", "spc_ops"]);
	});
});
