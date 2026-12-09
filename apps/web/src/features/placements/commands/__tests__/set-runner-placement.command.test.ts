import type { UnknownAction } from "@reduxjs/toolkit";
import { describe, expect, it } from "vitest";
import { withIdempotencyKey } from "@/core/commands/command";
import type { IPlacementsAdapter } from "../../adapters/placements.adapter";
import {
	createSetRunnerPlacementHandler,
	SetRunnerPlacementCommand,
} from "../set-runner-placement.command";

const choice = {
	runnerId: "run_a",
	repoId: "repo_web",
	mode: "folder",
	folder: "/Users/anna/src/web",
} as const;

describe("SetRunnerPlacementCommand handler", () => {
	it("is the remote set_runner_repo_placement command", () => {
		expect(withIdempotencyKey(SetRunnerPlacementCommand(choice), "k")).toMatchObject({
			type: "set_runner_repo_placement",
			kind: "remote",
		});
	});

	it("sends the choice with the command's key and dispatches nothing: the event arrives on the stream", async () => {
		const sent: unknown[] = [];
		const dispatched: UnknownAction[] = [];
		const adapter: IPlacementsAdapter = {
			listPlacements: () => Promise.reject(new Error("unused")),
			setPlacement: async (c, key) => {
				sent.push({ c, key });
			},
		};
		await createSetRunnerPlacementHandler(adapter)(
			withIdempotencyKey(SetRunnerPlacementCommand(choice), "k1"),
			{ dispatch: (a) => dispatched.push(a) },
		);
		expect(sent).toEqual([{ c: choice, key: "k1" }]);
		expect(dispatched).toEqual([]);
	});
});
