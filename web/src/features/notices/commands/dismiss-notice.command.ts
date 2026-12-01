import { type CommandHandler, defineCommand } from "@/core/commands/command";
import { noticeDismissed } from "@/core/store/notices.slice";

/** Local command: hides one notice. */
export const DismissNoticeCommand = defineCommand<{ noticeId: string }, void>(
	"dismiss_notice",
	"local",
);

export const dismissNoticeHandler: CommandHandler<ReturnType<typeof DismissNoticeCommand>> = (
	command,
	{ dispatch },
) => {
	dispatch(noticeDismissed(command.payload.noticeId));
};
