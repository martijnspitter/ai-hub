import { defineAction } from "@/core/actions/action";
import { CreateDevSessionCommand } from "../commands/create-dev-session.command";
import { DeleteSessionCommand } from "../commands/delete-session.command";
import { SetMeCommand } from "../commands/set-me.command";

/**
 * `session.setName` changes your display name (#402): `displayName` and your `version` (the `If-Match`).
 * `session.devSignIn` signs in with the dev login (ADR-0011): `email` and `displayName` (empty for known people). */
export const accountActions = [
	defineAction({
		id: "session.devSignIn",
		group: "app",
		label: "actions.session.devSignIn",
		where: "global",
		command: ({ data }) =>
			data.email
				? CreateDevSessionCommand({ email: data.email, displayName: data.displayName ?? "" })
				: null,
	}),
	defineAction({
		id: "session.setName",
		group: "preferences",
		label: "actions.session.setName",
		where: "global",
		command: ({ data }) =>
			data.displayName !== undefined && data.version !== undefined
				? SetMeCommand({ displayName: data.displayName, version: Number(data.version) })
				: null,
	}),
	defineAction({
		id: "session.signOut",
		group: "app",
		label: "actions.session.signOut",
		where: "global",
		command: () => DeleteSessionCommand(),
	}),
];
