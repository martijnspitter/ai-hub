import { defineAction } from "@/core/actions/action";
import { SetAgentProfileCommand } from "../commands/set-agent-profile.command";

/**
 * `profile.save` saves the owner's change to their agent's profile: only the fields that changed are in the context's
 * data (`name` ("" returns to the derived name), `description`, `expertise`, `preferredRepo`, `tags` as a comma-separated list).
 */
export const profileActions = [
	defineAction({
		id: "profile.save",
		group: "preferences",
		label: "actions.profile.save",
		where: "global",
		command: ({ data }) =>
			data.name === undefined &&
			data.description === undefined &&
			data.expertise === undefined &&
			data.tags === undefined &&
			data.preferredRepo === undefined
				? null
				: SetAgentProfileCommand({
						change: {
							...(data.name !== undefined ? { name: data.name } : {}),
							...(data.description !== undefined ? { description: data.description } : {}),
							...(data.expertise !== undefined ? { expertise: data.expertise } : {}),
							...(data.tags !== undefined
								? { tags: data.tags === "" ? [] : data.tags.split(",") }
								: {}),
							...(data.preferredRepo !== undefined ? { preferredRepo: data.preferredRepo } : {}),
						},
					}),
	}),
];
