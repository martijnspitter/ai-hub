import { describe, expect, it } from "vitest";
import { signedOut } from "@/core/store/session";
import { viewScopeEnded } from "@/core/store/view-scope";
import {
	scheduledCancellationChanged,
	scheduledCancellationsReducer,
	selectScheduledCancellation,
} from "../scheduled-cancellations.slice";

const cancellation = { id: "sch_1", where: "#dev", snippet: "Restart the swarm" };
const root = (state: ReturnType<typeof scheduledCancellationsReducer>) => ({
	scheduledCancellations: state,
});

describe("scheduled cancellations slice", () => {
	it("keeps the question of each scope until it is answered, and drops it with the scope or on sign-out", () => {
		let state = scheduledCancellationsReducer(
			undefined,
			scheduledCancellationChanged({ scope: "a", cancellation }),
		);
		expect(selectScheduledCancellation(root(state), "a")).toEqual(cancellation);
		expect(selectScheduledCancellation(root(state), "b")).toBeNull();

		const dropped = scheduledCancellationsReducer(
			state,
			scheduledCancellationChanged({ scope: "a", cancellation: null }),
		);
		expect(selectScheduledCancellation(root(dropped), "a")).toBeNull();

		expect(
			selectScheduledCancellation(
				root(scheduledCancellationsReducer(state, viewScopeEnded("a"))),
				"a",
			),
		).toBeNull();
		state = scheduledCancellationsReducer(state, signedOut());
		expect(selectScheduledCancellation(root(state), "a")).toBeNull();
	});
});
