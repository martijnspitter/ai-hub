import { type CommandResult, withQuietFailure } from "@/core/commands/command";
import type { ICommandBus } from "@/core/commands/command-bus";
import { createToken } from "@/core/di/container";
import { ChangeConnectionDraftCommand } from "../commands/change-connection-draft.command";
import { ListConnectionsCommand } from "../commands/list-connections.command";
import { PickPrivateKeyCommand } from "../commands/pick-private-key.command";
import type { ConnectionDraftChange } from "../types/connections.types";

export interface IConnectionsService {
	/** Reads the org's connections; a failure shows in the page, with no notice. */
	loadConnections(): Promise<CommandResult<void>>;
	/** The admin typed into the Connect dialog of a view, or the dialog closed (`null`). */
	changeDraft(scope: string, change: ConnectionDraftChange | null): Promise<CommandResult<void>>;
	/** The admin picked the App's `.pem` file for the dialog: its text becomes the draft's private key. */
	changeDraftFile(scope: string, file: Blob): Promise<CommandResult<void>>;
}

export const ConnectionsServiceToken = createToken<IConnectionsService>("ConnectionsService");

export class ConnectionsService implements IConnectionsService {
	readonly #bus: ICommandBus;

	constructor(bus: ICommandBus) {
		this.#bus = bus;
	}

	loadConnections(): Promise<CommandResult<void>> {
		return this.#bus.execute(withQuietFailure(ListConnectionsCommand()));
	}

	changeDraft(scope: string, change: ConnectionDraftChange | null): Promise<CommandResult<void>> {
		return this.#bus.execute(ChangeConnectionDraftCommand({ scope, change }));
	}

	changeDraftFile(scope: string, file: Blob): Promise<CommandResult<void>> {
		return this.#bus.execute(PickPrivateKeyCommand({ scope, file }));
	}
}
