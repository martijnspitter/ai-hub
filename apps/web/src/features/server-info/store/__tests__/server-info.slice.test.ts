import { describe, expect, it } from "vitest";
import type { ServerInfo } from "../../types/server-info.types";
import { serverInfoReceived, serverInfoReducer } from "../server-info.slice";

const info: ServerInfo = {
	version: "0.1.0",
	api_version: "0.1.0",
	instance_id: "6ad4d4d7-7101-4405-b822-8604a387dd78",
	dev: true,
	build: "dev",
	install_command: "",
};

describe("server info slice", () => {
	it("stores the received server info", () => {
		expect(serverInfoReducer(undefined, { type: "init" })).toEqual({ info: null, loaded: null });
		expect(serverInfoReducer(undefined, serverInfoReceived(info))).toEqual({ info, loaded: info });
	});

	it("remembers the first info as the build this page runs", () => {
		const newer = { ...info, version: "0.2.0" };
		let state = serverInfoReducer(undefined, serverInfoReceived(info));
		state = serverInfoReducer(state, serverInfoReceived(newer));
		expect(state).toEqual({ info: newer, loaded: info });
	});
});
