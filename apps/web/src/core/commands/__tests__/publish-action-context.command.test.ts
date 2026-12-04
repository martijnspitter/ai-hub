import type { UnknownAction } from "@reduxjs/toolkit";
import { describe, expect, it } from "vitest";
import { actionContextPublished } from "@/core/store/action-context.slice";
import {
	PublishActionContextCommand,
	publishActionContextHandler,
} from "../publish-action-context.command";

describe("PublishActionContextCommand handler", () => {
	it("dispatches actionContextPublished exactly once", async () => {
		const dispatched: UnknownAction[] = [];
		const payload = { scope: "s1", contexts: ["thread"], data: { closePath: "/me" } };

		await publishActionContextHandler(PublishActionContextCommand(payload), {
			dispatch: (action) => dispatched.push(action),
		});

		expect(dispatched).toEqual([actionContextPublished(payload)]);
	});
});
