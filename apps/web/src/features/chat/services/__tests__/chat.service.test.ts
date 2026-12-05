import { describe, expect, it } from "vitest";
import type { AnyCommand, CommandResult } from "@/core/commands/command";
import type { ICommandBus } from "@/core/commands/command-bus";
import { ChangeDraftCommand } from "../../commands/change-draft.command";
import { RestoreDraftCommand } from "../../commands/restore-draft.command";
import { ChatService } from "../chat.service";

function bus(answers: Record<string, CommandResult<unknown>>) {
	const executed: AnyCommand[] = [];
	const fake: ICommandBus = {
		execute: async (command) => {
			executed.push(command);
			return (answers[command.type] ?? { ok: true, value: undefined }) as never;
		},
	};
	return { fake, executed };
}

describe("ChatService.loadSpace", () => {
	it("loads a channel by name, else a direct conversation by id, else nothing", async () => {
		const { fake, executed } = bus({});
		const service = new ChatService(fake);

		await service.loadSpace("dev", null);
		await service.loadSpace(null, "spc_dm");
		await expect(service.loadSpace(null, null)).resolves.toEqual({ ok: true, value: undefined });

		expect(executed.map(({ type, payload }) => ({ type, payload }))).toEqual([
			{ type: "list_threads", payload: { channel: "dev" } },
			{ type: "list_direct_conversation_threads", payload: { conversationId: "spc_dm" } },
		]);
	});
});

describe("ChatService.changeDraft", () => {
	it("changes a composer's draft with ChangeDraftCommand", async () => {
		const { fake, executed } = bus({});

		await new ChatService(fake).changeDraft("s1", { text: "hi", caret: 2 });

		expect(executed).toEqual([
			ChangeDraftCommand({ scope: "s1", change: { text: "hi", caret: 2 } }),
		]);
	});
});

describe("ChatService draft persistence", () => {
	it("keeps a composer's text under its key and restores it", async () => {
		const { fake, executed } = bus({});
		const service = new ChatService(fake);

		await service.changeDraft("s1", { text: "hi" }, "k");
		await service.loadSavedDraft("s1", "k");

		expect(executed).toEqual([
			ChangeDraftCommand({ scope: "s1", change: { text: "hi" }, persistKey: "k" }),
			RestoreDraftCommand({ scope: "s1", persistKey: "k" }),
		]);
	});
});
