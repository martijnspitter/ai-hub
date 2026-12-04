import type { CommandResult } from "@/core/commands/command";
import type { ICommandBus } from "@/core/commands/command-bus";
import { createToken } from "@/core/di/container";
import { ChangeHandoffDraftCommand } from "../commands/change-handoff-draft.command";
import { CreateHandoffCommand } from "../commands/create-handoff.command";
import { ListAgentsCommand } from "../commands/list-agents.command";
import type { HandoffAgent, HandoffDraft, HandoffRequest } from "../types/handoffs.types";

export interface IHandoffsService {
	/** Reads the agents a handoff can ask. */
	loadAgents(): Promise<CommandResult<HandoffAgent[]>>;
	/** Asks an agent to take on work; the hub decides who may and tells the owner. */
	requestHandoff(request: HandoffRequest): Promise<CommandResult<void>>;
	/** Records what the requester typed into the form, or that it opened or closed. */
	changeDraft(scope: string, change: HandoffDraft): Promise<CommandResult<void>>;
}

export const HandoffsServiceToken = createToken<IHandoffsService>("HandoffsService");

export class HandoffsService implements IHandoffsService {
	readonly #bus: ICommandBus;
	readonly #newId: () => string;

	constructor(bus: ICommandBus, newId: () => string = () => crypto.randomUUID()) {
		this.#bus = bus;
		this.#newId = newId;
	}

	loadAgents(): Promise<CommandResult<HandoffAgent[]>> {
		return this.#bus.execute(ListAgentsCommand());
	}

	requestHandoff(request: HandoffRequest): Promise<CommandResult<void>> {
		return this.#bus.execute(CreateHandoffCommand({ request, key: this.#newId() }));
	}

	changeDraft(scope: string, change: HandoffDraft): Promise<CommandResult<void>> {
		return this.#bus.execute(ChangeHandoffDraftCommand({ scope, change }));
	}
}
