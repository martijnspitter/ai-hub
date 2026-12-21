import { type CommandResult, withQuietFailure } from "@/core/commands/command";
import type { ICommandBus } from "@/core/commands/command-bus";
import { createToken } from "@/core/di/container";
import { ChangeOrgDraftCommand } from "../commands/change-org-draft.command";
import { GetOrgCommand } from "../commands/get-org.command";
import { GetOrgSettingsCommand } from "../commands/get-org-settings.command";
import type { OrgDraftChange } from "../types/org.types";

export interface IOrgService {
	/** Reads the Org's public name; a failure leaves the product's name in its place, with no notice. */
	loadName(): Promise<CommandResult<void>>;
	/** Reads the Org's settings (admins); a failure shows in the page, with no notice. */
	loadSettings(): Promise<CommandResult<void>>;
	/** The admin typed into the form of a view, added or removed a chip, or the form closed (`null`). */
	changeDraft(scope: string, change: OrgDraftChange | null): Promise<CommandResult<void>>;
}

export const OrgServiceToken = createToken<IOrgService>("OrgService");

export class OrgService implements IOrgService {
	readonly #bus: ICommandBus;

	constructor(bus: ICommandBus) {
		this.#bus = bus;
	}

	loadName(): Promise<CommandResult<void>> {
		return this.#bus.execute(withQuietFailure(GetOrgCommand()));
	}

	loadSettings(): Promise<CommandResult<void>> {
		return this.#bus.execute(withQuietFailure(GetOrgSettingsCommand()));
	}

	changeDraft(scope: string, change: OrgDraftChange | null): Promise<CommandResult<void>> {
		return this.#bus.execute(ChangeOrgDraftCommand({ scope, change }));
	}
}
