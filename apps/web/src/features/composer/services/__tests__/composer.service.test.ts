import { describe, expect, it } from "vitest";
import type { AnyCommand } from "@/core/commands/command";
import type { ICommandBus } from "@/core/commands/command-bus";
import { ChangeDraftCommand } from "../../commands/change-draft.command";
import { ListUsersCommand } from "../../commands/list-users.command";
import { RestoreDraftCommand } from "../../commands/restore-draft.command";
import { ComposerService } from "../composer.service";

function bus() {
	const executed: AnyCommand[] = [];
	const fake: ICommandBus = {
		execute: async (command) => {
			executed.push(command);
			return { ok: true, value: undefined } as never;
		},
	};
	return { fake, executed };
}

describe("ComposerService.loadPeople", () => {
	it("reads the people with ListUsersCommand", async () => {
		const { fake, executed } = bus();

		await new ComposerService(fake).loadPeople();

		expect(executed).toEqual([ListUsersCommand()]);
	});
});

describe("ComposerService.changeDraft", () => {
	it("changes a composer's draft with ChangeDraftCommand", async () => {
		const { fake, executed } = bus();

		await new ComposerService(fake).changeDraft("s1", { text: "hi", caret: 2 });

		expect(executed).toEqual([
			ChangeDraftCommand({ scope: "s1", change: { text: "hi", caret: 2 } }),
		]);
	});
});

describe("ComposerService draft persistence", () => {
	it("keeps a composer's text under its key and restores it", async () => {
		const { fake, executed } = bus();
		const service = new ComposerService(fake);

		await service.changeDraft("s1", { text: "hi" }, "k");
		await service.loadSavedDraft("s1", "k");

		expect(executed).toEqual([
			ChangeDraftCommand({ scope: "s1", change: { text: "hi" }, persistKey: "k" }),
			RestoreDraftCommand({ scope: "s1", persistKey: "k" }),
		]);
	});
});
