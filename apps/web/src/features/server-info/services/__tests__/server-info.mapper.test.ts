import { describe, expect, it } from "vitest";
import type { ServerInfo } from "../../types/server-info.types";
import { toServerInfoViewModel } from "../server-info.mapper";

const info: ServerInfo = {
	version: "0.1.0",
	api_version: "0.1.0",
	instance_id: "6ad4d4d7-7101-4405-b822-8604a387dd78",
	dev: false,
	build: "release",
	install_command: "curl -fsSL https://hub.acme.test/install | sh",
};

describe("toServerInfoViewModel", () => {
	it("says release, with the command that adds another machine", () => {
		expect(toServerInfoViewModel(info)).toEqual({
			version: "Hub 0.1.0 · release",
			apiVersion: "API 0.1.0",
			devMode: false,
			noInstaller: null,
			install: {
				label: "To add another machine, run this on it:",
				command: "curl -fsSL https://hub.acme.test/install | sh",
			},
		});
	});

	it("says a release with no public URL is a release, without a command", () => {
		expect(toServerInfoViewModel({ ...info, install_command: "" })).toMatchObject({
			version: "Hub 0.1.0 · release",
			noInstaller: null,
			install: null,
		});
	});

	it("says a dev build has no installer, and keeps dev mode apart from it", () => {
		expect(
			toServerInfoViewModel({ ...info, build: "dev", install_command: "", dev: false }),
		).toMatchObject({
			version: "Hub 0.1.0 · dev build",
			devMode: false,
			noInstaller: "A dev build has no installer: people build hub from source.",
			install: null,
		});
		expect(toServerInfoViewModel({ ...info, dev: true }).devMode).toBe(true);
	});

	it("never shows a command a dev build was handed", () => {
		expect(toServerInfoViewModel({ ...info, build: "dev" }).install).toBeNull();
	});
});
