import type { UnknownAction } from "@reduxjs/toolkit";
import { describe, expect, it } from "vitest";
import { diffReadFailed } from "../../store/diffs.slice";
import { RecordDiffFailureCommand, recordDiffFailureHandler } from "../record-diff-failure.command";

describe("RecordDiffFailureCommand handler", () => {
	it("dispatches diffReadFailed exactly once", async () => {
		const dispatched: UnknownAction[] = [];

		await recordDiffFailureHandler(
			RecordDiffFailureCommand({ id: "art_1", code: "artifact_not_found" }),
			{ dispatch: (action) => dispatched.push(action) },
		);

		expect(dispatched).toEqual([diffReadFailed({ id: "art_1", code: "artifact_not_found" })]);
	});
});
