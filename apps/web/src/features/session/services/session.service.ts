import type { CommandResult } from "@/core/commands/command";
import type { ICommandBus } from "@/core/commands/command-bus";
import { createToken } from "@/core/di/container";
import { ChangeDevLoginCommand } from "../commands/change-dev-login.command";
import { GetBootstrapCommand } from "../commands/get-bootstrap.command";
import { ListLoginProvidersCommand } from "../commands/list-login-providers.command";
import { TakeLoginErrorCommand } from "../commands/take-login-error.command";
import type { DevLoginInput, LoginProvider } from "../types/session.types";

export interface ISessionService {
	/** Picks up the browser's session, if any. Resolves to whether it is signed in. */
	restore(): Promise<CommandResult<boolean>>;
	/** The person typed into the dev login form of a view scope. */
	changeDevLogin(scope: string, change: Partial<DevLoginInput>): Promise<void>;
	/** What the login screen needs: why the last Google sign-in failed (shown as a notice), and the ways to sign in. */
	loadLoginOptions(): Promise<CommandResult<readonly LoginProvider[]>>;
}

export const SessionServiceToken = createToken<ISessionService>("SessionService");

export class SessionService implements ISessionService {
	readonly #bus: ICommandBus;

	constructor(bus: ICommandBus) {
		this.#bus = bus;
	}

	restore(): Promise<CommandResult<boolean>> {
		return this.#bus.execute(GetBootstrapCommand());
	}

	async changeDevLogin(scope: string, change: Partial<DevLoginInput>): Promise<void> {
		await this.#bus.execute(ChangeDevLoginCommand({ scope, change }));
	}

	async loadLoginOptions(): Promise<CommandResult<readonly LoginProvider[]>> {
		await this.#bus.execute(TakeLoginErrorCommand());
		return this.#bus.execute(ListLoginProvidersCommand());
	}
}
