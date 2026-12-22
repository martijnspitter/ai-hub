import { HubApiClientToken } from "@/core/adapters/hub-api.adapter";
import type { CommandBus } from "@/core/commands/command-bus";
import { CommandBusToken } from "@/core/commands/command-bus";
import type { Container } from "@/core/di/container";
import { defineFeature } from "@/core/di/feature";
import { composerActions } from "./actions/composer.action";
import { ComposerAdapterToken, createComposerAdapter } from "./adapters/composer.adapter";
import {
	ComposerEditorAdapterToken,
	createComposerEditorAdapter,
} from "./adapters/composer-editor.adapter";
import {
	createDraftStorageAdapter,
	DraftStorageAdapterToken,
} from "./adapters/draft-storage.adapter";
import {
	AppendToDraftCommand,
	createAppendToDraftHandler,
} from "./commands/append-to-draft.command";
import {
	AttachComposerEditorCommand,
	createAttachComposerEditorHandler,
} from "./commands/attach-composer-editor.command";
import { ChangeDraftCommand, createChangeDraftHandler } from "./commands/change-draft.command";
import {
	CompleteMentionCommand,
	createCompleteMentionHandler,
} from "./commands/complete-mention.command";
import { createFormatDraftHandler, FormatDraftCommand } from "./commands/format-draft.command";
import { ListUsersCommand } from "./commands/list-users.command";
import { createRestoreDraftHandler, RestoreDraftCommand } from "./commands/restore-draft.command";
import { ComposerService, ComposerServiceToken } from "./services/composer.service";
import { composerEventTypes } from "./store/composer-events";
import { composerMeReducer } from "./store/composer-me.slice";
import { draftsReducer } from "./store/drafts.slice";
import { peopleReducer } from "./store/people.slice";

/** Wires the feature's adapters, service and command handlers into the app container and bus. */
function registerComposerFeature(container: Container, bus: CommandBus): void {
	container
		.register(ComposerAdapterToken, (c) => createComposerAdapter(c.resolve(HubApiClientToken)))
		.register(DraftStorageAdapterToken, () => createDraftStorageAdapter())
		.register(ComposerEditorAdapterToken, () => createComposerEditorAdapter())
		.register(ComposerServiceToken, (c) => new ComposerService(c.resolve(CommandBusToken)));
	const drafts = container.resolve(DraftStorageAdapterToken);
	const editors = container.resolve(ComposerEditorAdapterToken);
	bus
		.register(ListUsersCommand, ListUsersCommand.handler(container.resolve(ComposerAdapterToken)))
		.register(ChangeDraftCommand, createChangeDraftHandler(drafts))
		.register(AppendToDraftCommand, createAppendToDraftHandler(editors))
		.register(AttachComposerEditorCommand, createAttachComposerEditorHandler(editors))
		.register(FormatDraftCommand, createFormatDraftHandler(editors))
		.register(CompleteMentionCommand, createCompleteMentionHandler(editors))
		.register(RestoreDraftCommand, createRestoreDraftHandler(drafts));
}

/** The feature, as `app/features.ts` lists it. */
export const composerFeature = defineFeature({
	name: "composer",
	reducers: {
		composerMe: composerMeReducer,
		people: peopleReducer,
		drafts: draftsReducer,
	},
	eventTypes: composerEventTypes,
	actions: [...composerActions],
	register: ({ container, bus }) => registerComposerFeature(container, bus),
});
