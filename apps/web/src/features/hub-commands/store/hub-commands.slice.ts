import { createAction, createSlice, type Draft, type PayloadAction } from "@reduxjs/toolkit";
import { eventsReceived, isEventOfType } from "@/core/store/events";
import { nameChangeOf } from "@/core/store/name-changes";
import { signedOut } from "@/core/store/session";
import { viewScopeEnded } from "@/core/store/view-scope";
import type { HubExtension, Withdrawal } from "../types/hub-commands.types";
import {
	COMMAND_TURNED_OFF,
	COMMAND_TURNED_ON,
	EXTENSION_OFFERED,
	EXTENSION_WITHDRAWN,
} from "./hub-commands-events";

/** An admin is asked to confirm a withdrawal (`withdrawal`), or the question went away (`null`). */
export interface WithdrawalChange {
	readonly scope: string;
	readonly withdrawal: Withdrawal | null;
}

interface HubCommandsState {
	/** The hub's extensions, the default set first; null before the first read. */
	readonly extensions: HubExtension[] | null;
	/** An extension was offered since the read: only the hub knows what it holds now, so the page reads again. */
	readonly stale: boolean;
	/** The switches the events told about, by `<extension>/<command>`: a read that is older never undoes them. */
	readonly switches: Record<string, boolean>;
	/** The version each extension was withdrawn in: a read that is older never brings it back. */
	readonly withdrawn: Record<string, string>;
	/** Names of the admins who offered extensions, by user id. */
	readonly people: Record<string, string>;
	readonly withdrawals: Record<string, Withdrawal>;
}

const initialState: HubCommandsState = {
	extensions: null,
	stale: false,
	switches: {},
	withdrawn: {},
	people: {},
	withdrawals: {},
};

const keyOf = (extensionId: string, commandId: string) => `${extensionId}/${commandId}`;

/** `list_hub_extension_people` answered. */
export const hubCommandPeopleLoaded = createAction<readonly { id: string; name: string }[]>(
	"hubCommands/peopleLoaded",
);

/** An extension as the events since left it: its learned switches over the read's. */
function withLearned(
	extension: HubExtension,
	switches: Readonly<Record<string, boolean>>,
): HubExtension {
	return {
		...extension,
		commands: extension.commands.map((command) => {
			const learned = switches[keyOf(extension.id, command.id)];
			return learned === undefined ? command : { ...command, enabled: learned };
		}),
	};
}

function setSwitch(
	state: Draft<HubCommandsState>,
	extensionId: string,
	commandId: string,
	enabled: boolean,
): void {
	state.switches[keyOf(extensionId, commandId)] = enabled;
	if (state.extensions) {
		state.extensions = state.extensions.map((extension) =>
			extension.id === extensionId ? withLearned(extension, state.switches) : extension,
		);
	}
}

// Settings → Hub → Commands for admins (#738): seeded by `list_hub_extensions`, kept live by `command.turned_off`,
// `command.turned_on` and `extension.withdrawn` (merged: a snapshot can be older than an event that overtook it), and read
// again after `extension.offered` (the hub decides which switches a newer version keeps).
const hubCommandsSlice = createSlice({
	name: "hubCommands",
	initialState,
	reducers: {
		hubExtensionsLoaded(state, action: PayloadAction<HubExtension[]>) {
			state.extensions = action.payload
				.filter((extension) => state.withdrawn[extension.id] !== extension.version)
				.map((extension) => withLearned(extension, state.switches));
			state.stale = false;
		},
		withdrawalChanged(state, action: PayloadAction<WithdrawalChange>) {
			const { scope, withdrawal } = action.payload;
			if (withdrawal === null) {
				delete state.withdrawals[scope];
			} else {
				state.withdrawals[scope] = withdrawal;
			}
		},
	},
	extraReducers: (builder) => {
		builder
			.addCase(signedOut, () => initialState)
			.addCase(viewScopeEnded, (state, action) => {
				delete state.withdrawals[action.payload];
			})
			.addCase(hubCommandPeopleLoaded, (state, action) => {
				for (const person of action.payload) {
					state.people[person.id] = person.name;
				}
			})
			.addCase(eventsReceived, (state, action) => {
				for (const event of action.payload) {
					const rename = nameChangeOf(event);
					if (rename?.kind === "user" && rename.userId in state.people) {
						state.people[rename.userId] = rename.displayName;
					} else if (isEventOfType(event, COMMAND_TURNED_OFF)) {
						setSwitch(state, event.payload.extension_id, event.payload.command_id, false);
					} else if (isEventOfType(event, COMMAND_TURNED_ON)) {
						setSwitch(state, event.payload.extension_id, event.payload.command_id, true);
					} else if (isEventOfType(event, EXTENSION_WITHDRAWN)) {
						const { extension_id, version } = event.payload;
						state.withdrawn[extension_id] = version;
						// A withdrawal forgets the switches: offered again, its commands are on.
						for (const key of Object.keys(state.switches)) {
							if (key.startsWith(`${extension_id}/`)) {
								delete state.switches[key];
							}
						}
						if (state.extensions) {
							state.extensions = state.extensions.filter((e) => e.id !== extension_id);
						}
					} else if (isEventOfType(event, EXTENSION_OFFERED)) {
						delete state.withdrawn[event.payload.extension_id];
						if (event.actor.type === "user") {
							state.people[event.actor.id] = event.actor.display_name;
						}
						state.stale = true;
					}
				}
			});
	},
});

export const { hubExtensionsLoaded, withdrawalChanged } = hubCommandsSlice.actions;
export const hubCommandsReducer = hubCommandsSlice.reducer;

export interface HubCommandsRootState {
	readonly hubCommands: HubCommandsState;
}

export const selectHubExtensions = (state: HubCommandsRootState) => state.hubCommands.extensions;
export const selectHubExtensionsStale = (state: HubCommandsRootState) => state.hubCommands.stale;
export const selectHubCommandPeople = (state: HubCommandsRootState) => state.hubCommands.people;
export const selectWithdrawal = (state: HubCommandsRootState, scope: string): Withdrawal | null =>
	state.hubCommands.withdrawals[scope] ?? null;
