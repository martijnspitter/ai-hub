import { createSlice, type PayloadAction } from "@reduxjs/toolkit";
import { eventsReceived, isEventOfType } from "@/core/store/events";
import { nameChangeOf } from "@/core/store/name-changes";
import { signedOut } from "@/core/store/session";
import { viewScopeEnded } from "@/core/store/view-scope";
import type { MemberConfirmation, MemberRole, OrgMember } from "../types/members.types";
import {
	USER_DEACTIVATED,
	USER_JOINED,
	USER_REACTIVATED,
	USER_ROLE_CHANGED,
} from "./members-events";

/** An admin is asked to confirm (`confirmation`), or the question went away (`null`). */
export interface MemberConfirmationChange {
	readonly scope: string;
	readonly confirmation: MemberConfirmation | null;
}

/** What the events said about one person; the newest event wins, per field. */
interface Learned {
	readonly joined?: OrgMember;
	readonly displayName?: string;
	readonly role?: MemberRole;
	readonly deactivatedAt?: string | null;
}

interface MembersState {
	/** Everyone in the org; null before the first read. */
	readonly items: OrgMember[] | null;
	/** What events said, by user id: a snapshot can be older than an event that overtook it, so it never undoes these. */
	readonly learned: Record<string, Learned>;
	readonly confirmations: Record<string, MemberConfirmation>;
}

const initialState: MembersState = { items: null, learned: {}, confirmations: {} };

/** `known` (or the person the join event announced) with what the events said since. */
function resolved(known: OrgMember | undefined, learned: Learned | undefined): OrgMember | null {
	const base = known ?? learned?.joined;
	if (!base) {
		return null;
	}
	return {
		...base,
		...(learned?.displayName !== undefined ? { displayName: learned.displayName } : {}),
		...(learned?.role !== undefined ? { role: learned.role } : {}),
		...(learned?.deactivatedAt !== undefined ? { deactivatedAt: learned.deactivatedAt } : {}),
	};
}

function upsert(items: OrgMember[], member: OrgMember): OrgMember[] {
	return items.some((item) => item.id === member.id)
		? items.map((item) => (item.id === member.id ? member : item))
		: [...items, member];
}

const roleOf = (role: string): MemberRole => (role === "admin" ? "admin" : "member");

// The list is seeded by `list_users` and kept live by `user.joined`, `user.role_changed`, `user.deactivated` and
// `user.reactivated`: merged by id, and what an event said stays over an older snapshot.
const membersSlice = createSlice({
	name: "members",
	initialState,
	reducers: {
		membersLoaded(state, action: PayloadAction<OrgMember[]>) {
			const ids = new Set(action.payload.map((member) => member.id));
			const merged = action.payload.map((member) => resolved(member, state.learned[member.id]));
			const joined = Object.values(state.learned)
				.map((learned) => learned.joined)
				.filter((member): member is OrgMember => member !== undefined && !ids.has(member.id))
				.map((member) => resolved(member, state.learned[member.id]));
			state.items = [...merged, ...joined].filter((member): member is OrgMember => member !== null);
		},
		memberConfirmationChanged(state, action: PayloadAction<MemberConfirmationChange>) {
			const { scope, confirmation } = action.payload;
			if (confirmation === null) {
				delete state.confirmations[scope];
			} else {
				state.confirmations[scope] = confirmation;
			}
		},
	},
	extraReducers: (builder) => {
		builder
			.addCase(eventsReceived, (state, action) => {
				for (const event of action.payload) {
					const rename = nameChangeOf(event);
					let id: string | null = null;
					if (rename?.kind === "user") {
						id = rename.userId;
						state.learned[id] = { ...state.learned[id], displayName: rename.displayName };
					} else if (isEventOfType(event, USER_JOINED)) {
						const { user_id, handle, email, display_name, role } = event.payload;
						id = user_id;
						state.learned[id] = {
							...state.learned[id],
							joined: {
								id,
								handle,
								displayName: display_name,
								email,
								role: roleOf(role),
								deactivatedAt: null,
								createdAt: event.occurred_at,
							},
						};
					} else if (isEventOfType(event, USER_ROLE_CHANGED)) {
						id = event.payload.user_id;
						state.learned[id] = { ...state.learned[id], role: roleOf(event.payload.role) };
					} else if (isEventOfType(event, USER_DEACTIVATED)) {
						id = event.payload.user_id;
						state.learned[id] = { ...state.learned[id], deactivatedAt: event.occurred_at };
					} else if (isEventOfType(event, USER_REACTIVATED)) {
						id = event.payload.user_id;
						state.learned[id] = { ...state.learned[id], deactivatedAt: null };
					}
					if (id !== null && state.items) {
						const next = resolved(
							state.items.find((item) => item.id === id),
							state.learned[id],
						);
						if (next) {
							state.items = upsert(state.items, next);
						}
					}
				}
			})
			.addCase(viewScopeEnded, (state, action) => {
				delete state.confirmations[action.payload];
			})
			.addCase(signedOut, () => initialState);
	},
});

export const { membersLoaded, memberConfirmationChanged } = membersSlice.actions;
export const membersReducer = membersSlice.reducer;

export interface MembersRootState {
	readonly members: ReturnType<typeof membersReducer>;
}

export const selectMembers = (state: MembersRootState) => state.members.items;
export const selectMemberConfirmation = (state: MembersRootState, scope: string) =>
	state.members.confirmations[scope] ?? null;
