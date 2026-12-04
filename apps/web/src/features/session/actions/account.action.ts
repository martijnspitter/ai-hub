import { defineAction } from "@/core/actions/action";
import { CreateDevSessionCommand } from "../commands/create-dev-session.command";
import { DeleteSessionCommand } from "../commands/delete-session.command";

/** `session.devSignIn` signs in with the dev login (ADR-0011): `email` and `displayName` (empty for known people). */
export const accountActions = [
	defineAction({
		id: "session.devSignIn",
		label: "actions.session.devSignIn",
		where: "global",
		command: ({ data }) =>
			data.email
				? CreateDevSessionCommand({ email: data.email, displayName: data.displayName ?? "" })
				: null,
	}),
	defineAction({
		id: "session.signOut",
		label: "actions.session.signOut",
		where: "global",
		command: () => DeleteSessionCommand(),
	}),
];
