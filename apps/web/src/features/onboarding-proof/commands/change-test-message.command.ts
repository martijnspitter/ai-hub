import { type CommandHandler, defineCommand } from "@/core/commands/command";
import { testMessageChanged } from "../store/proof.slice";

/** Local command: the person edited the first message the Test it step sends. */
export const ChangeTestMessageCommand = defineCommand<{ scope: string; body: string }, void>(
	"change_test_message",
	"local",
);

export const changeTestMessageHandler: CommandHandler<
	ReturnType<typeof ChangeTestMessageCommand>
> = (command, { dispatch }) => {
	dispatch(testMessageChanged(command.payload));
};
