import { type CommandHandler, defineCommand } from "@/core/commands/command";
import { type MemberConfirmationChange, memberConfirmationChanged } from "../store/members.slice";

/** Local command: asks an admin to confirm a deactivation or their own demotion, or (`confirmation: null`) drops the question. */
export const ChangeMemberConfirmationCommand = defineCommand<MemberConfirmationChange, void>(
	"change_member_confirmation",
	"local",
);

export const changeMemberConfirmationHandler: CommandHandler<
	ReturnType<typeof ChangeMemberConfirmationCommand>
> = (command, { dispatch }) => {
	dispatch(memberConfirmationChanged(command.payload));
};
