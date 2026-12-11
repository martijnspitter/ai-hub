import type { CommandResult } from "@/core/commands/command";
import { withQuietFailure } from "@/core/commands/command";
import type { ICommandBus } from "@/core/commands/command-bus";
import { createToken } from "@/core/di/container";
import { ListMembersCommand } from "../commands/list-members.command";

export interface IMembersService {
	/** Reads everyone in the org; a failure shows in the page, with no notice. */
	loadMembers(): Promise<CommandResult<void>>;
}

export const MembersServiceToken = createToken<IMembersService>("MembersService");

export class MembersService implements IMembersService {
	readonly #bus: ICommandBus;

	constructor(bus: ICommandBus) {
		this.#bus = bus;
	}

	loadMembers(): Promise<CommandResult<void>> {
		return this.#bus.execute(withQuietFailure(ListMembersCommand()));
	}
}
