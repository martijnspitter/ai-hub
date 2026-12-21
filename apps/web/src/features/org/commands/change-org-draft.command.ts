import { type CommandHandler, defineCommand } from "@/core/commands/command";
import { type OrgDraftUpdate, orgDraftChanged } from "../store/org.slice";

/** Local command: an admin typed into the Org form of a view, added or removed a chip, or the form closed (`change: null`). */
export const ChangeOrgDraftCommand = defineCommand<OrgDraftUpdate, void>(
	"change_org_draft",
	"local",
);

export const changeOrgDraftHandler: CommandHandler<ReturnType<typeof ChangeOrgDraftCommand>> = (
	command,
	{ dispatch },
) => {
	dispatch(orgDraftChanged(command.payload));
};
