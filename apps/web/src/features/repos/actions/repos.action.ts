import { defineAction } from "@/core/actions/action";
import { AddRepoCommand } from "../commands/add-repo.command";
import { ChangeRepoRemovalCommand } from "../commands/change-repo-removal.command";
import { RemoveRepoCommand } from "../commands/remove-repo.command";

/**
 * The org's repo list in Settings → Hub → Repos (#617). Admins only: the hub decides (`admin_required`), the page only
 * offers these to the ones it knows are admins.
 *
 * - `repos.add` adds a repo: `remote`, and optionally `name` and `defaultBranch` (the hub defaults them). The Add form
 *   and a suggestion's Add run it.
 * - `repos.askRemove` asks to confirm a removal (`scope`, `repoId`, `remote`, `label`); `repos.cancelRemove` (`scope`)
 *   drops the question; `repos.remove` (`repoId`) is the confirmation.
 */
export const reposActions = [
	defineAction({
		id: "repos.add",
		group: "preferences",
		label: "actions.repos.add",
		where: "global",
		command: ({ data }) =>
			data.remote
				? AddRepoCommand({
						remote: data.remote,
						...(data.name ? { name: data.name } : {}),
						...(data.defaultBranch ? { defaultBranch: data.defaultBranch } : {}),
					})
				: null,
	}),
	defineAction({
		id: "repos.askRemove",
		group: "preferences",
		label: "actions.repos.askRemove",
		where: "global",
		command: ({ data }) =>
			data.scope && data.repoId
				? ChangeRepoRemovalCommand({
						scope: data.scope,
						removal: { id: data.repoId, remote: data.remote ?? "", label: data.label ?? "" },
					})
				: null,
	}),
	defineAction({
		id: "repos.cancelRemove",
		group: "preferences",
		label: "actions.repos.cancelRemove",
		where: "global",
		command: ({ data }) =>
			data.scope ? ChangeRepoRemovalCommand({ scope: data.scope, removal: null }) : null,
	}),
	defineAction({
		id: "repos.remove",
		group: "preferences",
		label: "actions.repos.remove",
		where: "global",
		command: ({ data }) => (data.repoId ? RemoveRepoCommand({ id: data.repoId }) : null),
	}),
];
