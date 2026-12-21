import { type CommandHandler, defineCommand } from "@/core/commands/command";
import type { IDraftStorageAdapter } from "../adapters/draft-storage.adapter";
import { draftChanged } from "../store/drafts.slice";

/** Local command: a composer opened, so the text kept for its `persistKey` (before a reload) comes back, caret at the end. */
export const RestoreDraftCommand = defineCommand<
	{ readonly scope: string; readonly persistKey: string },
	void
>("restore_draft", "local");

export function createRestoreDraftHandler(
	storage: IDraftStorageAdapter,
): CommandHandler<ReturnType<typeof RestoreDraftCommand>> {
	return (command, { dispatch }) => {
		const text = storage.load(command.payload.persistKey);
		if (text !== "") {
			dispatch(
				draftChanged({ scope: command.payload.scope, change: { text, caret: text.length } }),
			);
		}
	};
}
