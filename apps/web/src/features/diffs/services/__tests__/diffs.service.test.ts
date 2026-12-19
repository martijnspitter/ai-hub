import { describe, expect, it } from "vitest";
import type { AnyCommand, CommandResult } from "@/core/commands/command";
import type { ICommandBus } from "@/core/commands/command-bus";
import type { IDesignsService } from "@/features/designs";
import { GetArtifactContentCommand } from "../../commands/get-artifact-content.command";
import { RecordDiffFailureCommand } from "../../commands/record-diff-failure.command";
import { DiffsService } from "../diffs.service";

const ok: CommandResult<void> = { ok: true, value: undefined };
const refused = (code: string): CommandResult<void> => ({
	ok: false,
	failure: { code, title: "No" },
});

function service(artifact: CommandResult<void>, content: CommandResult<void>) {
	const executed: AnyCommand[] = [];
	const bus = {
		execute: async (command: AnyCommand) => {
			executed.push(command);
			return command.type === GetArtifactContentCommand.type ? content : ok;
		},
	} as unknown as ICommandBus;
	const artifacts: string[] = [];
	const designs = {
		loadArtifact: async (id: string) => {
			artifacts.push(id);
			return artifact;
		},
	} as unknown as IDesignsService;
	return { diffs: new DiffsService(bus, designs), executed, artifacts };
}

describe("DiffsService.loadDiff", () => {
	it("reads the artifact (its chain), the content and the thread with the comments, quietly, and keeps nothing when all worked", async () => {
		const { diffs, executed, artifacts } = service(ok, ok);
		expect((await diffs.loadDiff("art_a", "msg_root")).ok).toBe(true);
		expect(artifacts).toEqual(["art_a"]);
		expect(executed).toHaveLength(2);
		expect(executed[0]).toMatchObject({
			type: "get_artifact_content",
			payload: { id: "art_a" },
			meta: { quietFailure: true },
		});
		expect(executed[1]).toMatchObject({
			type: "get_thread",
			payload: { threadId: "msg_root" },
			meta: { quietFailure: true },
		});
	});

	it("keeps the problem code of an artifact the hub refused", async () => {
		const { diffs, executed } = service(
			refused("artifact_not_found"),
			refused("artifact_not_found"),
		);
		expect((await diffs.loadDiff("art_a", "msg_root")).ok).toBe(false);
		expect(executed.at(-1)).toMatchObject({
			type: RecordDiffFailureCommand.type,
			payload: { id: "art_a", code: "artifact_not_found" },
		});
	});

	it("keeps the problem code of a content the hub refused, an artifact it knows", async () => {
		const { diffs, executed } = service(ok, refused("artifact_withdrawn"));
		expect((await diffs.loadDiff("art_a", "msg_root")).ok).toBe(false);
		expect(executed.at(-1)?.payload).toEqual({ id: "art_a", code: "artifact_withdrawn" });
	});
});
