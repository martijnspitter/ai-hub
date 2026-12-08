import { defineReadCommand } from "@/core/commands/read-command";
import type { ILoginAdapter } from "../adapters/login.adapter";
import { loginProvidersReceived } from "../store/session.slice";

/** operationId `list_login_providers`: which sign-in options the login screen offers. */
export const ListLoginProvidersCommand = defineReadCommand({
	type: "list_login_providers",
	read: (a: ILoginAdapter) => a.listLoginProviders(),
	store: (providers) => loginProvidersReceived(providers.map((provider) => provider.id)),
	returns: true,
});
