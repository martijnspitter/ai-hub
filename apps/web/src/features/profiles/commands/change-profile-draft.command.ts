import { type CommandHandler, defineCommand } from "@/core/commands/command";
import { type ProfileDraftChange, profileDraftChanged } from "../store/profiles.slice";

/** Local command: the owner typed into the profile form. */
export const ChangeProfileDraftCommand = defineCommand<ProfileDraftChange, void>(
	"change_profile_draft",
	"local",
);

export const changeProfileDraftHandler: CommandHandler<
	ReturnType<typeof ChangeProfileDraftCommand>
> = (command, { dispatch }) => {
	dispatch(profileDraftChanged(command.payload));
};
