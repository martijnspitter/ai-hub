import type { UnknownAction } from "@reduxjs/toolkit";
import { describe, expect, it } from "vitest";
import { HubApiProblem } from "@/core/adapters/hub-api.adapter";
import type { IServerInfoAdapter } from "../../adapters/server-info.adapter";
import { serverInfoReceived } from "../../store/server-info.slice";
import type { ServerInfo } from "../../types/server-info.types";
import { createGetServerInfoHandler, GetServerInfoCommand } from "../get-server-info.command";

const info: ServerInfo = {
	version: "0.1.0",
	api_version: "0.1.0",
	instance_id: "6ad4d4d7-7101-4405-b822-8604a387dd78",
	dev: true,
};

function run(adapter: IServerInfoAdapter) {
	const dispatched: UnknownAction[] = [];
	const result = createGetServerInfoHandler(adapter)(GetServerInfoCommand(), {
		dispatch: (action) => dispatched.push(action),
	});
	return { result, dispatched };
}

describe("GetServerInfoCommand handler", () => {
	it("is the remote get_server_info command", () => {
		expect(GetServerInfoCommand()).toMatchObject({ type: "get_server_info", kind: "remote" });
	});

	it("dispatches the received info exactly once and returns it", async () => {
		const { result, dispatched } = run({ getServerInfo: async () => info });

		await expect(result).resolves.toEqual(info);
		expect(dispatched).toHaveLength(1);
		expect(dispatched[0]).toEqual(serverInfoReceived(info));
	});

	it("dispatches nothing when the adapter fails", async () => {
		const problem = new HubApiProblem({
			type: "about:blank",
			title: "Internal Server Error",
			status: 500,
			code: "internal",
		});
		const { result, dispatched } = run({
			getServerInfo: () => Promise.reject(problem),
		});

		await expect(result).rejects.toBe(problem);
		expect(dispatched).toHaveLength(0);
	});
});
