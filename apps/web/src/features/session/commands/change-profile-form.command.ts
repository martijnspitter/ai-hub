import { type CommandHandler, defineCommand } from "@/core/commands/command";
import { type ProfileFormChange, profileFormChanged } from "../store/profile-form.slice";

/** Local command: the person typed into the Settings → Profile form, or it was reloaded under them. */
export const ChangeProfileFormCommand = defineCommand<ProfileFormChange, void>(
	"change_profile_form",
	"local",
);

export const changeProfileFormHandler: CommandHandler<
	ReturnType<typeof ChangeProfileFormCommand>
> = (command, { dispatch }) => {
	dispatch(profileFormChanged(command.payload));
};
