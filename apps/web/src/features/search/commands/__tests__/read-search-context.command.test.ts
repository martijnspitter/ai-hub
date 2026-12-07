import type { UnknownAction } from "@reduxjs/toolkit";
import { describe, expect, it } from "vitest";
import { searchContextLoaded } from "../../store/search.slice";
import {
	createReadSearchContextHandler,
	ReadSearchContextCommand,
} from "../read-search-context.command";

describe("ReadSearchContextCommand handler", () => {
	it("reads around the hit and dispatches the context once, for the scope", async () => {
		const dispatched: UnknownAction[] = [];
		const asked: unknown[][] = [];
		const signal = new AbortController().signal;
		const handler = createReadSearchContextHandler({
			search: async () => ({ hits: [], nextCursor: null }),
			readContext: async (...args) => {
				asked.push(args);
				return [{ id: "m2", author: "Anna", body: "hello" }];
			},
		});

		await handler(
			ReadSearchContextCommand({ scope: "s1", threadId: "t1", messageId: "m2", signal }),
			{ dispatch: (action) => dispatched.push(action) },
		);

		expect(asked).toEqual([["t1", "m2", signal]]);
		expect(dispatched).toEqual([
			searchContextLoaded({
				scope: "s1",
				context: {
					threadId: "t1",
					messageId: "m2",
					messages: [{ id: "m2", author: "Anna", body: "hello" }],
				},
			}),
		]);
	});
});
