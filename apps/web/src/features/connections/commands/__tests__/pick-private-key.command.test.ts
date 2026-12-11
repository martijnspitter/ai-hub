import type { UnknownAction } from "@reduxjs/toolkit";
import { describe, expect, it } from "vitest";
import type { IConnectionInputAdapter } from "../../adapters/connection-input.adapter";
import { connectionDraftChanged } from "../../store/connections.slice";
import { createPickPrivateKeyHandler, PickPrivateKeyCommand } from "../pick-private-key.command";

describe("PickPrivateKeyCommand handler", () => {
	it("reads the picked file through the adapter and dispatches its text into the draft exactly once", async () => {
		const dispatched: UnknownAction[] = [];
		const input: IConnectionInputAdapter = {
			readTextFile: async () => "example-private-key-body",
			generateSecret: () => "unused",
		};
		await createPickPrivateKeyHandler(input)(
			PickPrivateKeyCommand({ scope: "s1", file: new Blob(["ignored"]) }),
			{ dispatch: (a) => dispatched.push(a) },
		);
		expect(dispatched).toEqual([
			connectionDraftChanged({ scope: "s1", change: { privateKey: "example-private-key-body" } }),
		]);
	});

	it("dispatches nothing when the file can't be read", async () => {
		const dispatched: UnknownAction[] = [];
		const input: IConnectionInputAdapter = {
			readTextFile: () => Promise.reject(new Error("unreadable")),
			generateSecret: () => "unused",
		};
		await expect(
			createPickPrivateKeyHandler(input)(
				PickPrivateKeyCommand({ scope: "s1", file: new Blob([]) }),
				{ dispatch: (a) => dispatched.push(a) },
			),
		).rejects.toThrow("unreadable");
		expect(dispatched).toEqual([]);
	});
});
