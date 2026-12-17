import { describe, expect, it } from "vitest";
import type { ServerInfo } from "../../types/server-info.types";
import { toVersionNoticeViewModel } from "../version-notice.mapper";

const info = (version: string, api_version = "0.1.0"): ServerInfo => ({
	version,
	api_version,
	instance_id: "6ad4d4d7-7101-4405-b822-8604a387dd78",
	dev: false,
	build: "release",
	install_command: "",
});

describe("toVersionNoticeViewModel", () => {
	it("says nothing before the hub was read, or while the version is the same", () => {
		expect(toVersionNoticeViewModel(null, null)).toEqual({ kind: "none" });
		expect(toVersionNoticeViewModel(info("0.1.0"), null)).toEqual({ kind: "none" });
		expect(toVersionNoticeViewModel(info("0.1.0"), info("0.1.0"))).toEqual({ kind: "none" });
	});

	it("offers a reload for a newer version", () => {
		expect(toVersionNoticeViewModel(info("0.1.0"), info("0.1.1"))).toMatchObject({
			kind: "newer",
			title: "A new version of the hub is running",
			reloadLabel: "Reload",
		});
	});

	it("blocks when the API is outside the compatibility window", () => {
		expect(toVersionNoticeViewModel(info("0.1.0"), info("0.5.0", "0.5.0"))).toMatchObject({
			kind: "incompatible",
			title: "This page is out of date",
		});
	});
});
