import { createSlice, type PayloadAction } from "@reduxjs/toolkit";
import { eventsReceived, isEventOfType } from "@/core/store/events";
import { signedOut } from "@/core/store/session";
import { viewScopeEnded } from "@/core/store/view-scope";
import type {
	ConnectionDraft,
	ConnectionDraftChange,
	ConnectionFailure,
	ConnectionRevocation,
	OrgConnection,
} from "../types/connections.types";
import { CONNECTION_CREATED, CONNECTION_REVOKED } from "./connections-events";

/** The Connect dialog of a view changed: `change` is merged into the draft; `null` drops it (cancel, success, unmount). */
export interface ConnectionDraftUpdate {
	readonly scope: string;
	readonly change: ConnectionDraftChange | null;
}

/** An admin is asked to confirm a revocation (`revocation`), or the question went away (`null`). */
export interface ConnectionRevocationUpdate {
	readonly scope: string;
	readonly revocation: ConnectionRevocation | null;
}

interface ConnectionsState {
	/** Every connection of the org, newest first; null before the first read. */
	readonly items: OrgConnection[] | null;
	/** The hub answered `master_key_missing`: Connect can't work until the operator sets `HUB_MASTER_KEY`. Its answer, hint included. */
	readonly masterKeyMissing: ConnectionFailure | null;
	/** The Connect dialogs by view scope: the only place a secret lives in the browser (ADR-0012). */
	readonly drafts: Record<string, ConnectionDraft>;
	readonly revocations: Record<string, ConnectionRevocation>;
}

const initialState: ConnectionsState = {
	items: null,
	masterKeyMissing: null,
	drafts: {},
	revocations: {},
};

const emptyFields = {
	appId: "",
	installationId: "",
	privateKey: "",
	apiKey: "",
	webhookSecret: "",
	failure: null,
} as const;

/** A revoked connection stays revoked: a snapshot older than the event that revoked it must not bring it back. */
function merged(known: OrgConnection | undefined, incoming: OrgConnection): OrgConnection {
	return known?.status === "revoked" && incoming.status === "active" ? known : incoming;
}

function upsert(items: OrgConnection[], incoming: OrgConnection): OrgConnection[] {
	const known = items.find((item) => item.id === incoming.id);
	const next = items.filter((item) => item.id !== incoming.id);
	next.push(merged(known, incoming));
	return next.sort((a, b) => b.createdAt.localeCompare(a.createdAt));
}

// The list is seeded by `list_connections` and kept live by `connection.created` and `connection.revoked`: merged by id,
// and a snapshot never undoes a revocation an event already brought. Secrets exist only in `drafts`, by view scope.
const connectionsSlice = createSlice({
	name: "connections",
	initialState,
	reducers: {
		connectionsLoaded(state, action: PayloadAction<OrgConnection[]>) {
			let items = state.items ?? [];
			for (const connection of action.payload) {
				items = upsert(items, connection);
			}
			state.items = items;
		},
		connectionDraftChanged(state, action: PayloadAction<ConnectionDraftUpdate>) {
			const { scope, change } = action.payload;
			if (change === null) {
				delete state.drafts[scope];
				return;
			}
			const known = state.drafts[scope];
			const kind = change.kind ?? known?.kind;
			if (!kind) {
				return;
			}
			const { failure, ...fields } = change;
			// Typing again answers the hub's last complaint; only a new answer replaces it.
			const next: ConnectionDraft = {
				...(known ?? emptyFields),
				...fields,
				kind,
				failure:
					failure !== undefined
						? failure
						: Object.keys(fields).length > 0
							? null
							: (known?.failure ?? null),
			};
			state.drafts[scope] = next;
			if (failure?.code === "master_key_missing") {
				state.masterKeyMissing = failure;
			}
		},
		connectionRevocationChanged(state, action: PayloadAction<ConnectionRevocationUpdate>) {
			const { scope, revocation } = action.payload;
			if (revocation === null) {
				delete state.revocations[scope];
			} else {
				state.revocations[scope] = revocation;
			}
		},
	},
	extraReducers: (builder) => {
		builder
			.addCase(eventsReceived, (state, action) => {
				for (const event of action.payload) {
					if (isEventOfType(event, CONNECTION_CREATED)) {
						const { connection_id, kind, app_id, installation_id, workspace, teams } =
							event.payload;
						state.masterKeyMissing = null;
						if (state.items) {
							// The event says nothing of the webhook: what a read already told stays (#651).
							const known = state.items.find((item) => item.id === connection_id);
							state.items = upsert(state.items, {
								id: connection_id,
								kind,
								status: "active",
								appId: app_id,
								installationId: installation_id,
								workspace: workspace ?? "",
								teams: teams ?? [],
								createdBy: { id: event.actor.id, name: event.actor.display_name },
								createdAt: event.occurred_at,
								revokedBy: null,
								revokedAt: null,
								lastDeliveryAt: known?.lastDeliveryAt ?? null,
								lastRejectedAt: known?.lastRejectedAt ?? null,
								lastRejectedReason: known?.lastRejectedReason ?? null,
							});
						}
					} else if (isEventOfType(event, CONNECTION_REVOKED) && state.items) {
						const at = state.items.findIndex((item) => item.id === event.payload.connection_id);
						const known = state.items[at];
						if (known) {
							state.items[at] = {
								...known,
								status: "revoked",
								revokedBy: { id: event.actor.id, name: event.actor.display_name },
								revokedAt: event.occurred_at,
							};
						}
					}
				}
			})
			.addCase(viewScopeEnded, (state, action) => {
				delete state.drafts[action.payload];
				delete state.revocations[action.payload];
			})
			.addCase(signedOut, () => initialState);
	},
});

export const { connectionsLoaded, connectionDraftChanged, connectionRevocationChanged } =
	connectionsSlice.actions;
export const connectionsReducer = connectionsSlice.reducer;

export interface ConnectionsRootState {
	readonly connections: ReturnType<typeof connectionsReducer>;
}

export const selectConnections = (state: ConnectionsRootState) => state.connections.items;
export const selectMasterKeyMissing = (state: ConnectionsRootState) =>
	state.connections.masterKeyMissing;
export const selectConnectionDraft = (state: ConnectionsRootState, scope: string) =>
	state.connections.drafts[scope] ?? null;
export const selectConnectionRevocation = (state: ConnectionsRootState, scope: string) =>
	state.connections.revocations[scope] ?? null;
