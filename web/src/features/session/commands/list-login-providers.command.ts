import { type CommandHandler, defineCommand } from "@/core/commands/command";
import type { ILoginAdapter } from "../adapters/login.adapter";
import { loginProvidersReceived } from "../store/session.slice";
import type { LoginProvider } from "../types/session.types";

/** operationId `list_login_providers`: which sign-in options the login screen offers. */
export const ListLoginProvidersCommand = defineCommand<void, readonly LoginProvider[]>(
	"list_login_providers",
	"remote",
);

export function createListLoginProvidersHandler(
	adapter: ILoginAdapter,
): CommandHandler<ReturnType<typeof ListLoginProvidersCommand>> {
	return async (_command, { dispatch }) => {
		const providers = await adapter.listLoginProviders();
		dispatch(loginProvidersReceived(providers.map((provider) => provider.id)));
		return providers;
	};
}
