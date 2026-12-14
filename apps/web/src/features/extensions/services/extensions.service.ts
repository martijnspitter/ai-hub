import { type CommandResult, withQuietFailure } from "@/core/commands/command";
import type { ICommandBus } from "@/core/commands/command-bus";
import { createToken } from "@/core/di/container";
import type { IViewScopeService } from "@/core/services/view-scope.service";
import { ChangeFormCommand } from "../commands/change-form.command";
import { GetThreadReferencesCommand } from "../commands/get-thread-references.command";
import { ListCommandsCommand } from "../commands/list-commands.command";
import type { FormDraft } from "../types/extensions.types";

export interface IExtensionsService {
	/** Reads the catalog; quietly, because the events keep it current after and the list just stays as it was. */
	loadCommands(): Promise<CommandResult<void>>;
	/** Records what was typed into an argument form, or the hub's refusal of its run. */
	changeDraft(scope: string, change: Partial<FormDraft>): Promise<CommandResult<void>>;
	/**
	 * Reads the thread's pull requests and issues for the argument form of `scope` (#732); quietly, as the form still takes a
	 * typed one when it fails. Its status is `references`.
	 */
	loadReferences(scope: string, threadId: string): Promise<CommandResult<void>>;
}

export const ExtensionsServiceToken = createToken<IExtensionsService>("ExtensionsService");

export class ExtensionsService implements IExtensionsService {
	readonly #bus: ICommandBus;
	readonly #scopes: IViewScopeService;

	constructor(bus: ICommandBus, scopes: IViewScopeService) {
		this.#bus = bus;
		this.#scopes = scopes;
	}

	loadReferences(scope: string, threadId: string): Promise<CommandResult<void>> {
		return this.#scopes.track(scope, "references", () =>
			this.#bus.execute(withQuietFailure(GetThreadReferencesCommand({ scope, threadId }))),
		);
	}

	loadCommands(): Promise<CommandResult<void>> {
		return this.#bus.execute(withQuietFailure(ListCommandsCommand()));
	}

	changeDraft(scope: string, change: Partial<FormDraft>): Promise<CommandResult<void>> {
		return this.#bus.execute(ChangeFormCommand({ scope, change }));
	}
}
