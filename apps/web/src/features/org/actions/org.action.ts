import { defineAction } from "@/core/actions/action";
import { withQuietFailure } from "@/core/commands/command";
import { orgListOf, SetOrgCommand } from "../commands/set-org.command";

/**
 * `org.save` saves an admin's change to the Org: `version` (the `If-Match`) and what changed: `name`, `domains` and
 * `emails` (one value per line; present and empty means an empty list). A refusal shows in the form with the hub's hint,
 * so no notice repeats it.
 */
export const orgActions = [
	defineAction({
		id: "org.save",
		group: "preferences",
		label: "actions.org.save",
		where: "global",
		command: ({ data }) =>
			data.version === undefined ||
			(data.name === undefined && data.domains === undefined && data.emails === undefined)
				? null
				: withQuietFailure(
						SetOrgCommand({
							version: Number(data.version),
							change: {
								...(data.name !== undefined ? { name: data.name } : {}),
								...(data.domains !== undefined ? { domains: orgListOf(data.domains) } : {}),
								...(data.emails !== undefined ? { emails: orgListOf(data.emails) } : {}),
							},
						}),
					),
	}),
];
