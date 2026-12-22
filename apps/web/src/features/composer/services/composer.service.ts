import type { CommandResult } from "@/core/commands/command";
import type { ICommandBus } from "@/core/commands/command-bus";
import { createToken } from "@/core/di/container";
import type { MarkdownEditorHandle } from "@/shared/ui/markdown-editor";
import { AttachComposerEditorCommand } from "../commands/attach-composer-editor.command";
import { ChangeDraftCommand } from "../commands/change-draft.command";
import { CompleteMentionCommand } from "../commands/complete-mention.command";
import { ListUsersCommand } from "../commands/list-users.command";
import { RestoreDraftCommand } from "../commands/restore-draft.command";
import type { Draft } from "../types/composer.types";

export interface IComposerService {
	/** Everyone in the org, for @ autocomplete. */
	loadPeople(): Promise<CommandResult<void>>;
	/** The person typed into the composer of a view scope, moved its caret or picked a suggestion. */
	changeDraft(scope: string, change: Partial<Draft>, persistKey?: string): Promise<void>;
	/** A composer opened: brings back the text kept for its key before a reload. */
	loadSavedDraft(scope: string, persistKey: string): Promise<void>;
	/** The Markdown editor of a composer mounted (its handle) or unmounted (null), for the commands that act on it (a selection, like the caret). */
	changeEditor(scope: string, editor: MarkdownEditorHandle | null): Promise<void>;
	/** A suggestion was picked (the draft changes as the editor reports it): the last `length` characters before the caret become `text`. */
	changeMention(scope: string, length: number, text: string): Promise<void>;
}

export const ComposerServiceToken = createToken<IComposerService>("ComposerService");

export class ComposerService implements IComposerService {
	readonly #bus: ICommandBus;

	constructor(bus: ICommandBus) {
		this.#bus = bus;
	}

	loadPeople(): Promise<CommandResult<void>> {
		return this.#bus.execute(ListUsersCommand());
	}

	async changeDraft(scope: string, change: Partial<Draft>, persistKey?: string): Promise<void> {
		await this.#bus.execute(
			ChangeDraftCommand(persistKey ? { scope, change, persistKey } : { scope, change }),
		);
	}

	async loadSavedDraft(scope: string, persistKey: string): Promise<void> {
		await this.#bus.execute(RestoreDraftCommand({ scope, persistKey }));
	}

	async changeEditor(scope: string, editor: MarkdownEditorHandle | null): Promise<void> {
		await this.#bus.execute(AttachComposerEditorCommand({ scope, editor }));
	}

	async changeMention(scope: string, length: number, text: string): Promise<void> {
		await this.#bus.execute(CompleteMentionCommand({ scope, length, text }));
	}
}
