import { defineReadCommand } from "@/core/commands/read-command";
import type { IMembersAdapter } from "../adapters/members.adapter";
import { membersLoaded } from "../store/members.slice";

/**
 * Reads everyone in the org (`list_users`, deactivated people included), what Settings → Hub → Members lists. Named
 * `list_members` because the chat feature already registers a `list_users` command (the people to mention).
 */
export const ListMembersCommand = defineReadCommand({
	type: "list_members",
	read: (a: IMembersAdapter) => a.listMembers(),
	store: membersLoaded,
});
