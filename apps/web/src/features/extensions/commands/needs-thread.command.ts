import { type CommandHandler, defineCommand } from "@/core/commands/command";
import { translate } from "@/core/i18n/translate";
import { noticeRaised } from "@/core/store/notices.slice";

/**
 * Local command: a command was run where no thread is on screen. It runs in a thread (the daemon refuses one without),
 * so this says so instead of queueing it.
 */
export const NeedsThreadCommand = defineCommand<void, void>("command_needs_thread", "local");

export const needsThreadHandler: CommandHandler<ReturnType<typeof NeedsThreadCommand>> = (
	_command,
	{ dispatch },
) => {
	dispatch(
		noticeRaised({
			code: "command_needs_thread",
			title: translate("extensions.needsThread.title"),
			hint: translate("extensions.needsThread.hint"),
		}),
	);
};
