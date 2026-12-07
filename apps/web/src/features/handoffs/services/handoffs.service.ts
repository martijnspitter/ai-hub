import type { CommandResult } from "@/core/commands/command";
import type { ICommandBus } from "@/core/commands/command-bus";
import { createToken } from "@/core/di/container";
import { ChangeHandoffDraftCommand } from "../commands/change-handoff-draft.command";
import { ListAgentsCommand } from "../commands/list-agents.command";
import type { HandoffAgent, HandoffDraft } from "../types/handoffs.types";

export interface IHandoffsService {
	/** Reads the agents a handoff can ask. */
	loadAgents(): Promise<CommandResult<HandoffAgent[]>>;
	/** Records what the requester typed into the form of a thread, or that it opened or closed. */
	changeDraft(threadId: string, change: HandoffDraft): Promise<CommandResult<void>>;
}

export const HandoffsServiceToken = createToken<IHandoffsService>("HandoffsService");

export class HandoffsService implements IHandoffsService {
	readonly #bus: ICommandBus;

	constructor(bus: ICommandBus) {
		this.#bus = bus;
	}

	loadAgents(): Promise<CommandResult<HandoffAgent[]>> {
		return this.#bus.execute(ListAgentsCommand());
	}

	changeDraft(threadId: string, change: HandoffDraft): Promise<CommandResult<void>> {
		return this.#bus.execute(ChangeHandoffDraftCommand({ threadId, change }));
	}
}
