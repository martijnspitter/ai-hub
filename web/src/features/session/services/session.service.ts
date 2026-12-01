import type { CommandResult } from "@/core/commands/command";
import type { ICommandBus } from "@/core/commands/command-bus";
import { createToken } from "@/core/di/container";
import { CreateDevSessionCommand } from "../commands/create-dev-session.command";
import { DeleteSessionCommand } from "../commands/delete-session.command";
import { GetBootstrapCommand } from "../commands/get-bootstrap.command";
import type { DevLoginInput } from "../types/session.types";

export interface ISessionService {
	/** Picks up the browser's session, if any. Resolves to whether it is signed in. */
	restore(): Promise<CommandResult<boolean>>;
	/** Dev login, then bootstrap. */
	signIn(input: DevLoginInput): Promise<CommandResult<boolean>>;
	signOut(): Promise<CommandResult<void>>;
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

	signOut(): Promise<CommandResult<void>> {
		return this.#bus.execute(DeleteSessionCommand());
	}
}
