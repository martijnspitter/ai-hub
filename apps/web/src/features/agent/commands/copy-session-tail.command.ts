import type { IClipboardAdapter } from "@/core/adapters/clipboard.adapter";
import { type CommandHandler, defineCommand } from "@/core/commands/command";
import { translate } from "@/core/i18n/translate";
import { infoRaised, noticeRaised } from "@/core/store/notices.slice";
import { sessionTailCommand } from "../services/session-tail.mapper";

/**
 * Local command (#413): puts `hub session tail <ses_…> --follow` on the clipboard and says so in a toast, with the runner's
 * name (`runnerName`, "" when unknown) because that is the machine to run it on. Nothing about the transcript passes here.
 */
export const CopySessionTailCommand = defineCommand<
	{ readonly sessionId: string; readonly runnerName: string },
	boolean
>("copy_session_tail", "local");

export function createCopySessionTailHandler(
	clipboard: IClipboardAdapter,
): CommandHandler<ReturnType<typeof CopySessionTailCommand>> {
	return async (command, { dispatch }) => {
		const { sessionId, runnerName } = command.payload;
		const copied = await clipboard.writeText(sessionTailCommand(sessionId));
		dispatch(
			copied
				? infoRaised(
						runnerName
							? translate("session.tail.copiedOn", { runner: runnerName })
							: translate("session.tail.copied"),
					)
				: noticeRaised({ code: "clipboard_denied", title: translate("session.tail.denied") }),
		);
		return copied;
	};
}
