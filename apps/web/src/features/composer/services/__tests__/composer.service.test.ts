import { describe, expect, it } from "vitest";
import type { AnyCommand } from "@/core/commands/command";
import type { ICommandBus } from "@/core/commands/command-bus";
import type { MarkdownEditorHandle } from "@/shared/ui/markdown-editor";
import { AttachComposerEditorCommand } from "../../commands/attach-composer-editor.command";
import { ChangeDraftCommand } from "../../commands/change-draft.command";
import { CompleteMentionCommand } from "../../commands/complete-mention.command";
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

		await new ComposerService(fake).changeDraft("s1", { text: "hi", active: 0 });

		expect(executed).toEqual([
			ChangeDraftCommand({ scope: "s1", change: { text: "hi", active: 0 } }),
		]);
	});
});

describe("ComposerService editor", () => {
	it("hands the editor's handle over, and takes it back, with AttachComposerEditorCommand", async () => {
		const { fake, executed } = bus();
		const editor = { focus: () => {} } as unknown as MarkdownEditorHandle;
		const service = new ComposerService(fake);

		await service.changeEditor("s1", editor);
		await service.changeEditor("s1", null);

		expect(executed).toEqual([
			AttachComposerEditorCommand({ scope: "s1", editor }),
			AttachComposerEditorCommand({ scope: "s1", editor: null }),
		]);
	});

	it("completes a picked mention with CompleteMentionCommand", async () => {
		const { fake, executed } = bus();

		await new ComposerService(fake).changeMention("s1", 3, "@anna ");

		expect(executed).toEqual([CompleteMentionCommand({ scope: "s1", length: 3, text: "@anna " })]);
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
