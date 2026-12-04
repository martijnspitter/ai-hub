import type { IClipboardAdapter } from "../adapters/clipboard.adapter";
import { type CommandHandler, defineCommand } from "./command";

/** Local command: puts text (a code block's code) on the clipboard. Resolves to whether the browser allowed it. */
export const CopyTextCommand = defineCommand<{ readonly text: string }, boolean>(
	"copy_text",
	"local",
);

/** The clipboard is not state: the handler dispatches nothing. */
export function createCopyTextHandler(
	clipboard: IClipboardAdapter,
): CommandHandler<ReturnType<typeof CopyTextCommand>> {
	return (command) => clipboard.writeText(command.payload.text);
}
