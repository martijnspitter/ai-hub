import { createSlice, type PayloadAction } from "@reduxjs/toolkit";
import { eventsReceived, isEventOfType } from "@/core/store/events";
import { bootstrapReceived, signedOut } from "@/core/store/session";
import { viewScopeEnded } from "@/core/store/view-scope";
import type { OverviewReference } from "@/features/references";
import { toCatalogCommand } from "../services/catalog.mapper";
import type {
	CatalogCommand,
	FormDraft,
	FormDraftChange,
	Invocation,
} from "../types/extensions.types";
import {
	COMMAND_FINISHED,
	COMMAND_INVOKED,
	COMMAND_RESULT_POSTED,
	COMMAND_STARTED,
	COMMAND_TURNED_OFF,
	COMMAND_TURNED_ON,
	EXTENSION_OFFERED,
	EXTENSION_REGISTERED,
	EXTENSION_UNLINKED,
	EXTENSION_WITHDRAWN,
} from "./extensions-events";

interface ExtensionsState {
	readonly myUserId: string | null;
	/** Your linked extensions' commands, by extension and the manifest's order. */
	readonly commands: CatalogCommand[];
	/** `list_commands` was read once: the catalog is not just "empty yet". */
	readonly loaded: boolean;
	/** An admin changed the hub's commands since the last read (#738): the views that offer the catalog read it again. */
	readonly stale: boolean;
	/** Extensions an event changed: a read that comes after it can be older, so it doesn't overwrite them. */
	readonly changedByEvent: string[];
	/** The invocations the events told about, by id, oldest first. */
	readonly invocations: Record<string, Invocation>;
	/** What is typed into an argument form, by the form's view scope. */
	readonly forms: Record<string, FormDraft>;
	/** The thread's pull requests and issues an argument form offers (#732), by the form's view scope. */
	readonly references: Record<string, OverviewReference[]>;
}

const initialState: ExtensionsState = {
	myUserId: null,
	commands: [],
	loaded: false,
	stale: false,
	changedByEvent: [],
	invocations: {},
	forms: {},
	references: {},
};

const emptyForm: FormDraft = { values: {}, refusal: null, tried: false };

// The catalog is seeded by `list_commands` and kept by `extension.registered` (it replaces that extension's commands)
// and `extension.unlinked`. Only your own unit's events count: the catalog is personal. The hub's own commands are the
// same for everyone: an offer, a withdrawal or a switch drops what is surely gone and asks for a fresh read.
const extensionsSlice = createSlice({
	name: "extensions",
	initialState,
	reducers: {
		commandsLoaded(state, action: PayloadAction<CatalogCommand[]>) {
			const kept = state.commands.filter((c) => state.changedByEvent.includes(c.extensionId));
			state.commands = [
				...action.payload.filter((c) => !state.changedByEvent.includes(c.extensionId)),
				...kept,
			];
			state.loaded = true;
			state.stale = false;
		},
		referencesLoaded(state, action: PayloadAction<{ scope: string; items: OverviewReference[] }>) {
			// Never changed in place, so its readonly arrays are kept as they are.
			state.references[action.payload.scope] = action.payload
				.items as unknown as (typeof state.references)[string];
		},
		formChanged(state, action: PayloadAction<FormDraftChange>) {
			const { scope, change } = action.payload;
			state.forms[scope] = { ...(state.forms[scope] ?? emptyForm), ...change };
		},
	},
	extraReducers: (builder) => {
		builder
			.addCase(signedOut, () => initialState)
			.addCase(bootstrapReceived, (state, action) => {
				state.myUserId = action.payload.me.user.id;
			})
			.addCase(viewScopeEnded, (state, action) => {
				delete state.forms[action.payload];
				delete state.references[action.payload];
			})
			.addCase(eventsReceived, (state, action) => {
				for (const event of action.payload) {
					if (isEventOfType(event, EXTENSION_REGISTERED)) {
						const { user_id, extension_id, name, commands = [] } = event.payload;
						if (state.myUserId !== null && user_id !== state.myUserId) {
							continue;
						}
						const replaced = commands.map((c) => toCatalogCommand({ id: extension_id, name }, c));
						const at = state.commands.findIndex((c) => c.extensionId === extension_id);
						state.commands = state.commands.filter((c) => c.extensionId !== extension_id);
						state.commands.splice(at === -1 ? state.commands.length : at, 0, ...replaced);
						markChanged(state, extension_id);
					} else if (isEventOfType(event, EXTENSION_UNLINKED)) {
						const { user_id, extension_id } = event.payload;
						if (state.myUserId === null || user_id === state.myUserId) {
							state.commands = state.commands.filter((c) => c.extensionId !== extension_id);
							markChanged(state, extension_id);
						}
					} else if (isEventOfType(event, EXTENSION_WITHDRAWN)) {
						const { extension_id } = event.payload;
						state.commands = state.commands.filter(
							(c) => c.source !== "hub" || c.extensionId !== extension_id,
						);
						state.stale = true;
					} else if (isEventOfType(event, COMMAND_TURNED_OFF)) {
						const { extension_id, command_id } = event.payload;
						state.commands = state.commands.filter(
							(c) => c.source !== "hub" || c.extensionId !== extension_id || c.id !== command_id,
						);
						state.stale = true;
					} else if (
						isEventOfType(event, EXTENSION_OFFERED) ||
						isEventOfType(event, COMMAND_TURNED_ON)
					) {
						state.stale = true;
					} else if (isEventOfType(event, COMMAND_INVOKED)) {
						const p = event.payload;
						state.invocations[p.invocation_id] = {
							id: p.invocation_id,
							extensionId: p.extension_id,
							commandId: p.command_id,
							threadId: p.thread_id ?? null,
							userId: p.user_id,
							state: "queued",
							runnerOffline: p.runner_offline === true,
							reason: "",
							args: p.args ?? {},
							references: Object.keys(p.references ?? {})
								.sort()
								.flatMap((id) => {
									const r = p.references?.[id];
									return r ? [{ kind: r.kind, label: r.label, url: r.url, state: r.state }] : [];
								}),
							output: p.output
								? {
										layout: p.output.layout,
										sections: p.output.sections.map((s) => ({ id: s.id, title: s.title })),
									}
								: null,
							resultMessageId: null,
						};
					} else if (isEventOfType(event, COMMAND_STARTED)) {
						const known = state.invocations[event.payload.invocation_id];
						if (known) {
							known.state = "running";
						}
					} else if (isEventOfType(event, COMMAND_RESULT_POSTED)) {
						const known = state.invocations[event.payload.invocation_id];
						if (known) {
							known.resultMessageId = event.payload.message_id;
						}
					} else if (isEventOfType(event, COMMAND_FINISHED)) {
						const known = state.invocations[event.payload.invocation_id];
						if (known) {
							known.state = event.payload.state === "failed" ? "failed" : "done";
							known.reason = event.payload.reason ?? "";
						}
					}
				}
			});
	},
});

function markChanged(state: ExtensionsState, extensionId: string): void {
	if (!state.changedByEvent.includes(extensionId)) {
		state.changedByEvent.push(extensionId);
	}
}

export const { commandsLoaded, formChanged, referencesLoaded } = extensionsSlice.actions;
export const extensionsReducer = extensionsSlice.reducer;

export interface ExtensionsRootState {
	readonly extensions: ExtensionsState;
}

export const selectLoaded = (state: ExtensionsRootState) => state.extensions.loaded;
export const selectStale = (state: ExtensionsRootState) => state.extensions.stale;
export const selectCommands = (state: ExtensionsRootState) => state.extensions.commands;
export const selectInvocations = (state: ExtensionsRootState) => state.extensions.invocations;
export const selectMyUserId = (state: ExtensionsRootState) => state.extensions.myUserId;
export const selectForm = (state: ExtensionsRootState, scope: string): FormDraft | undefined =>
	state.extensions.forms[scope];
export const selectReferences = (
	state: ExtensionsRootState,
	scope: string,
): OverviewReference[] | undefined => state.extensions.references[scope];
