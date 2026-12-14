import { type CommandHandler, defineCommand } from "@/core/commands/command";
import { type WithdrawalChange, withdrawalChanged } from "../store/hub-commands.slice";

/** Local command: asks an admin to confirm withdrawing an extension, or (`withdrawal: null`) drops the question. */
export const ChangeWithdrawalCommand = defineCommand<WithdrawalChange, void>(
	"change_withdrawal",
	"local",
);

export const changeWithdrawalHandler: CommandHandler<ReturnType<typeof ChangeWithdrawalCommand>> = (
	command,
	{ dispatch },
) => {
	dispatch(withdrawalChanged(command.payload));
};
