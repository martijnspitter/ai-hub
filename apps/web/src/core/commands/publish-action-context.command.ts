import {
	type ActionContextPublication,
	actionContextPublished,
} from "../store/action-context.slice";
import { type CommandHandler, defineCommand } from "./command";

/**
 * Local command: a view tells the action system what is on screen (its contexts, such as `thread`, and the values the
 * actions' commands need, such as the open thread), by its view scope. It ends with the scope.
 */
export const PublishActionContextCommand = defineCommand<ActionContextPublication, void>(
	"publish_action_context",
	"local",
);

export const publishActionContextHandler: CommandHandler<
	ReturnType<typeof PublishActionContextCommand>
> = (command, { dispatch }) => {
	dispatch(actionContextPublished(command.payload));
};
