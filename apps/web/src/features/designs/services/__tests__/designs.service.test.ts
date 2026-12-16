import { describe, expect, it } from "vitest";
import type { AnyCommand, CommandResult } from "@/core/commands/command";
import type { ICommandBus } from "@/core/commands/command-bus";
import { GetArtifactCommand } from "../../commands/get-artifact.command";
import { RecordArtifactFailureCommand } from "../../commands/record-artifact-failure.command";
import { DesignsService } from "../designs.service";

function busAnswering(result: CommandResult<void>) {
	const executed: AnyCommand[] = [];
	const bus = {
		execute: async (command: AnyCommand) => {
			executed.push(command);
			return command.kind === "remote" ? result : { ok: true, value: undefined };
		},
	} as unknown as ICommandBus;
	return { bus, executed };
}

describe("DesignsService.loadArtifact", () => {
	it("reads quietly, and keeps nothing when the read worked", async () => {
		const { bus, executed } = busAnswering({ ok: true, value: undefined });
		const result = await new DesignsService(bus).loadArtifact("art_a");
		expect(result.ok).toBe(true);
		expect(executed).toHaveLength(1);
		expect(executed[0]).toMatchObject({
			type: GetArtifactCommand.type,
			payload: { id: "art_a" },
			meta: { quietFailure: true },
		});
	});

	it("keeps the problem code of a refused read for the tile or the viewer", async () => {
		const { bus, executed } = busAnswering({
			ok: false,
			failure: { code: "artifact_not_found", title: "Not found" },
		});
		const result = await new DesignsService(bus).loadArtifact("art_a");
		expect(result.ok).toBe(false);
		expect(executed.map((command) => command.type)).toEqual([
			GetArtifactCommand.type,
			RecordArtifactFailureCommand.type,
		]);
		expect(executed[1]?.payload).toEqual({ id: "art_a", code: "artifact_not_found" });
	});
});
