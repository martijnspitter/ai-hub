import type { CommandResult } from "@/core/commands/command";
import type { ICommandBus } from "@/core/commands/command-bus";
import { createToken } from "@/core/di/container";
import { ChangeDevLoginCommand } from "../commands/change-dev-login.command";
import { CreateDevSessionCommand } from "../commands/create-dev-session.command";
import { DeleteSessionCommand } from "../commands/delete-session.command";
import { GetBootstrapCommand } from "../commands/get-bootstrap.command";
import { ListLoginProvidersCommand } from "../commands/list-login-providers.command";
import { TakeLoginErrorCommand } from "../commands/take-login-error.command";
import type { DevLoginInput, LoginProvider } from "../types/session.types";

export interface ISessionService {
	/** Picks up the browser's session, if any. Resolves to whether it is signed in. */
	restore(): Promise<CommandResult<boolean>>;
	/** Dev login, then bootstrap. */
	signIn(input: DevLoginInput): Promise<CommandResult<boolean>>;
	/** The person typed into the dev login form of a view scope. */
	changeDevLogin(scope: string, change: Partial<DevLoginInput>): Promise<void>;
	signOut(): Promise<CommandResult<void>>;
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

	async signIn(input: DevLoginInput): Promise<CommandResult<boolean>> {
		const signedIn = await this.#bus.execute(
			CreateDevSessionCommand({ email: input.email.trim(), displayName: input.displayName.trim() }),
		);
		if (!signedIn.ok) {
			return signedIn;
		}
		return this.restore();
	}

	async changeDevLogin(scope: string, change: Partial<DevLoginInput>): Promise<void> {
		await this.#bus.execute(ChangeDevLoginCommand({ scope, change }));
	}

	signOut(): Promise<CommandResult<void>> {
		return this.#bus.execute(DeleteSessionCommand());
	}

	async loadLoginOptions(): Promise<CommandResult<readonly LoginProvider[]>> {
		await this.#bus.execute(TakeLoginErrorCommand());
		return this.#bus.execute(ListLoginProvidersCommand());
	}
}
