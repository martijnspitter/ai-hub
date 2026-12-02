import { describe, expect, it } from "vitest";
import {
	requestSettled,
	requestStarted,
	requestsReducer,
	selectRequestStatus,
} from "../requests.slice";
import { viewScopeEnded } from "../view-scope";

const statusOf = (state: ReturnType<typeof requestsReducer>, scope: string, name: string) =>
	selectRequestStatus({ requests: state }, scope, name);

describe("requests slice", () => {
	it("has no status before a request starts", () => {
		expect(statusOf(requestsReducer(undefined, { type: "init" }), "s1", "space")).toBeNull();
	});

	it("is pending once started, then done or failed as its run settles", () => {
		const started = requestsReducer(
			undefined,
			requestStarted({ scope: "s1", name: "space", run: "r1" }),
		);
		expect(statusOf(started, "s1", "space")).toBe("pending");

		const ready = requestsReducer(
			started,
			requestSettled({ scope: "s1", name: "space", run: "r1", ok: true }),
		);
		expect(statusOf(ready, "s1", "space")).toBe("done");

		const failed = requestsReducer(
			started,
			requestSettled({ scope: "s1", name: "space", run: "r1", ok: false }),
		);
		expect(statusOf(failed, "s1", "space")).toBe("failed");
	});

	it("ignores the answer to an older run", () => {
		let state = requestsReducer(
			undefined,
			requestStarted({ scope: "s1", name: "space", run: "r1" }),
		);
		state = requestsReducer(state, requestStarted({ scope: "s1", name: "space", run: "r2" }));
		state = requestsReducer(
			state,
			requestSettled({ scope: "s1", name: "space", run: "r1", ok: false }),
		);

		expect(statusOf(state, "s1", "space")).toBe("pending");
	});

	it("keeps each scope's requests apart and drops them when the scope ends", () => {
		let state = requestsReducer(
			undefined,
			requestStarted({ scope: "s1", name: "space", run: "r1" }),
		);
		state = requestsReducer(state, requestStarted({ scope: "s2", name: "space", run: "r2" }));
		state = requestsReducer(state, viewScopeEnded("s1"));
		state = requestsReducer(
			state,
			requestSettled({ scope: "s1", name: "space", run: "r1", ok: true }),
		);

		expect(statusOf(state, "s1", "space")).toBeNull();
		expect(statusOf(state, "s2", "space")).toBe("pending");
	});
});
