import type { UnknownAction } from "@reduxjs/toolkit";
import { describe, expect, it } from "vitest";
import { createReloadAppHandler, ReloadAppCommand } from "../reload-app.command";

describe("ReloadAppCommand handler", () => {
	it("reloads the page and dispatches nothing", async () => {
		const dispatched: UnknownAction[] = [];
		const reloads: string[] = [];
		const handler = createReloadAppHandler({ reload: () => void reloads.push("reload") });

		await handler(ReloadAppCommand(), { dispatch: (action) => dispatched.push(action) });

		expect(reloads).toHaveLength(1);
		expect(dispatched).toEqual([]);
	});
});
