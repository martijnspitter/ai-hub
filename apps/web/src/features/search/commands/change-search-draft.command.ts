import { type CommandHandler, defineCommand } from "@/core/commands/command";
import { searchDraftChanged } from "../store/search.slice";

export interface SearchDraftChange {
	readonly scope: string;
	/** The query the page shows (the URL's): the text only counts while it is still that. */
	readonly base: string;
	readonly text: string;
}

/** Local: the text of the search page's box. */
export const ChangeSearchDraftCommand = defineCommand<SearchDraftChange, void>(
	"change_search_draft",
	"local",
);

export const changeSearchDraftHandler: CommandHandler<
	ReturnType<typeof ChangeSearchDraftCommand>
> = (command, { dispatch }) => {
	dispatch(searchDraftChanged(command.payload));
};
