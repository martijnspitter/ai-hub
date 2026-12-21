import { type CommandHandler, defineCommand } from "@/core/commands/command";
import type { IDraftStorageAdapter } from "../adapters/draft-storage.adapter";
import { type DraftChange, draftChanged } from "../store/drafts.slice";

/**
 * Local command: the person typed into a composer, moved its caret or picked a suggestion. With a `persistKey` the
 * text is also kept for the tab (a reload brings it back).
 */
export const ChangeDraftCommand = defineCommand<
	DraftChange & { readonly persistKey?: string },
	void
>("change_draft", "local");

export function createChangeDraftHandler(
	storage: IDraftStorageAdapter,
): CommandHandler<ReturnType<typeof ChangeDraftCommand>> {
	return (command, { dispatch }) => {
		const { persistKey, ...change } = command.payload;
		dispatch(draftChanged(change));
		if (persistKey && change.change.text !== undefined) {
			storage.save(persistKey, change.change.text);
		}
	};
}
