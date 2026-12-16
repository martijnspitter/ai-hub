import type { UnknownAction } from "@reduxjs/toolkit";
import { describe, expect, it } from "vitest";
import { artifactReadFailed } from "../../store/designs.slice";
import {
	RecordArtifactFailureCommand,
	recordArtifactFailureHandler,
} from "../record-artifact-failure.command";

describe("RecordArtifactFailureCommand handler", () => {
	it("is a local command that dispatches artifactReadFailed exactly once", () => {
		const payload = { id: "art_a", code: "artifact_not_found" };
		const dispatched: UnknownAction[] = [];
		void recordArtifactFailureHandler(RecordArtifactFailureCommand(payload), {
			dispatch: (action) => dispatched.push(action),
		});
		expect(RecordArtifactFailureCommand(payload).kind).toBe("local");
		expect(dispatched).toEqual([artifactReadFailed(payload)]);
	});
});
