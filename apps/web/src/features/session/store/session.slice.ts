import { createSlice, type PayloadAction } from "@reduxjs/toolkit";
import { eventsReceived, isEventOfType } from "@/core/store/events";
import { nameChangeOf } from "@/core/store/name-changes";
import { bootstrapReceived, meRefreshed, signedOut } from "@/core/store/session";
import { derivedAgentName } from "@/shared/lib/actor-names";
import type { Me } from "../types/session.types";
import { USER_ROLE_CHANGED } from "./session-events";

/** `unknown` until the first bootstrap answers. */
type SessionStatus = "unknown" | "signedOut" | "signedIn";

export interface SessionState {
	readonly status: SessionStatus;
	readonly me: Me | null;
	/** Ids of the ways to sign in (`list_login_providers`), once loaded. Not event-sourced: kept on sign-out. */
	readonly providers: readonly string[] | null;
}

const initialState: SessionState = { status: "unknown", me: null, providers: null };

const sessionSlice = createSlice({
	name: "session",
	initialState,
	reducers: {
		loginProvidersReceived(state, action: PayloadAction<readonly string[]>) {
			state.providers = [...action.payload];
		},
	},
	extraReducers: (builder) => {
		builder
			.addCase(bootstrapReceived, (state, action) => {
				state.status = "signedIn";
				state.me = action.payload.me;
			})
			.addCase(meRefreshed, (state, action) => {
				state.me = action.payload;
			})
			.addCase(eventsReceived, (state, action) => {
				for (const event of action.payload) {
					// Another admin made you a member (or an admin): the Hub settings follow, with no reload.
					if (
						state.me &&
						isEventOfType(event, USER_ROLE_CHANGED) &&
						event.payload.user_id === state.me.user.id
					) {
						state.me = {
							...state.me,
							user: { ...state.me.user, role: event.payload.role === "admin" ? "admin" : "member" },
						};
						continue;
					}
					const rename = nameChangeOf(event);
					if (!state.me || !rename) {
						continue;
					}
					const { user, agent } = state.me;
					if (rename.kind === "user" && rename.userId === user.id) {
						// Every change of your profile is one version more: what the next change sends as `If-Match`.
						const derived = agent.display_name === derivedAgentName(user.display_name);
						state.me = {
							...state.me,
							user: {
								...user,
								display_name: rename.displayName,
								version: (user.version ?? 1) + 1,
							},
							agent: derived
								? { ...agent, display_name: derivedAgentName(rename.displayName) }
								: agent,
							acting_as:
								state.me.acting_as.id === user.id
									? { ...state.me.acting_as, display_name: rename.displayName }
									: state.me.acting_as,
						};
					} else if (rename.kind === "agent" && rename.agentId === agent.id) {
						const { custom_name: _old, mention_name: _oldMention, ...rest } = agent;
						state.me = {
							...state.me,
							agent: {
								...rest,
								display_name: rename.displayName,
								...(rename.customName ? { custom_name: rename.customName } : {}),
								...(rename.mentionName ? { mention_name: rename.mentionName } : {}),
							},
							acting_as:
								state.me.acting_as.id === agent.id
									? { ...state.me.acting_as, display_name: rename.displayName }
									: state.me.acting_as,
						};
					}
				}
			})
			.addCase(signedOut, (state) => ({
				status: "signedOut",
				me: null,
				providers: state.providers,
			}));
	},
});

export const { loginProvidersReceived } = sessionSlice.actions;
export const sessionReducer = sessionSlice.reducer;

export interface SessionRootState {
	readonly session: SessionState;
}

export const selectSession = (state: SessionRootState) => state.session;
