import { type CommandHandler, defineCommand } from "@/core/commands/command";
import { type AddressedChange, addressedChanged } from "../store/addressed.slice";

/** Local command: the person removed a "For …'s agent" chip, so these handles are who the messages are for now. */
export const ChangeAddressedCommand = defineCommand<AddressedChange, void>(
	"change_addressed",
	"local",
);

export const changeAddressedHandler: CommandHandler<ReturnType<typeof ChangeAddressedCommand>> = (
	command,
	{ dispatch },
) => {
	dispatch(addressedChanged(command.payload));
};
