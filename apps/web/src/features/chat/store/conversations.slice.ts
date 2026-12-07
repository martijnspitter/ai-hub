import { createEntityAdapter, createSelector, createSlice } from "@reduxjs/toolkit";
import { eventsReceived, isEventOfType } from "@/core/store/events";
import { nameChangeOf } from "@/core/store/name-changes";
import { bootstrapReceived, signedOut } from "@/core/store/session";
import { MESSAGE_POSTED, type MessagePostedPayload } from "@/features/channels";
import { renamedActor } from "@/shared/lib/actor-names";
import { compareTimestamps } from "@/shared/lib/timestamps";
import type {
	Actor,
	ChatMe,
	DirectConversation,
	DirectConversationCreatedPayload,
	ParticipantAddedPayload,
} from "../types/chat.types";
import { DIRECT_CONVERSATION_CREATED, PARTICIPANT_ADDED } from "./chat-events";
import { conversationsLoaded } from "./snapshots";

const activity = (conversation: DirectConversation) =>
	conversation.lastActivityAt ?? conversation.createdAt;

const conversations = createEntityAdapter<DirectConversation>({
	// Latest activity first, like `list_direct_conversations`.
	sortComparer: (a, b) => compareTimestamps(activity(b), activity(a)) || b.id.localeCompare(a.id),
});

interface ConversationsState {
	readonly me: ChatMe | null;
	readonly conversations: ReturnType<typeof conversations.getInitialState>;
	/** Profiles by actor id, from every snapshot and event that names someone, so labels need no lookup. */
	readonly actors: Readonly<Record<string, Actor>>;
	/** Whether `list_direct_conversations` has answered once: until then "no conversation" may just be unknown. */
	readonly loaded: boolean;
}

const initialState: ConversationsState = {
	me: null,
	conversations: conversations.getInitialState(),
	actors: {},
	loaded: false,
};

const later = (a: string | null, b: string | null) =>
	a === null ? b : b === null ? a : compareTimestamps(a, b) >= 0 ? a : b;

// Client-side projection of direct conversations (mirrors the server's messaging projector): seeded by
// `list_direct_conversations`, kept live by `direct_conversation.*` and `message.posted`.
const conversationsSlice = createSlice({
	name: "conversations",
	initialState,
	reducers: {},
	extraReducers: (builder) => {
		builder
			.addCase(bootstrapReceived, (state, action) => {
				const { user, agent, acting_as } = action.payload.me;
				const userActor: Actor = {
					type: "user",
					id: user.id,
					handle: user.handle,
					display_name: user.display_name,
				};
				const agentActor: Actor = {
					type: "agent",
					id: agent.id,
					handle: agent.handle,
					display_name: agent.display_name,
					on_behalf_of: userActor,
				};
				state.me = { actor: acting_as, user: userActor, agent: agentActor };
				state.actors[user.id] = userActor;
				state.actors[agent.id] = agentActor;
			})
			.addCase(conversationsLoaded, (state, action) => {
				state.loaded = true;
				for (const { conversation, participants } of action.payload) {
					const known = state.conversations.entities[conversation.id];
					conversations.setOne(state.conversations, {
						...conversation,
						lastActivityAt: later(conversation.lastActivityAt, known?.lastActivityAt ?? null),
					});
					for (const participant of participants) {
						state.actors[participant.id] = participant;
					}
				}
			})
			.addCase(eventsReceived, (state, action) => {
				for (const event of action.payload) {
					const rename = nameChangeOf(event);
					if (rename) {
						// Names follow a rename (#402): the profiles known so far, and who you are.
						for (const [id, actor] of Object.entries(state.actors)) {
							state.actors[id] = renamedActor(actor, rename);
						}
						if (state.me) {
							state.me = {
								...state.me,
								actor: renamedActor(state.me.actor, rename),
								user: renamedActor(state.me.user, rename),
								agent: renamedActor(state.me.agent, rename),
							};
						}
						continue;
					}
					state.actors[event.actor.id] = event.actor;
					if (isEventOfType<DirectConversationCreatedPayload>(event, DIRECT_CONVERSATION_CREATED)) {
						const { space_id, participants } = event.payload;
						if (!state.conversations.entities[space_id]) {
							conversations.addOne(state.conversations, {
								id: space_id,
								participantIds: [...participants],
								createdAt: event.occurred_at,
								lastActivityAt: null,
							});
						}
					} else if (isEventOfType<ParticipantAddedPayload>(event, PARTICIPANT_ADDED)) {
						const known = state.conversations.entities[event.payload.space_id];
						if (known && !known.participantIds.includes(event.payload.actor_id)) {
							known.participantIds = [...known.participantIds, event.payload.actor_id];
						}
					} else if (isEventOfType<MessagePostedPayload>(event, MESSAGE_POSTED)) {
						const known = state.conversations.entities[event.payload.space_id];
						if (known) {
							conversations.updateOne(state.conversations, {
								id: known.id,
								changes: { lastActivityAt: later(known.lastActivityAt, event.occurred_at) },
							});
						}
					}
				}
			})
			.addCase(signedOut, () => initialState);
	},
});

export const conversationsReducer = conversationsSlice.reducer;

export interface ConversationsRootState {
	readonly conversations: ReturnType<typeof conversationsReducer>;
}

const selectors = conversations.getSelectors(
	(state: ConversationsRootState) => state.conversations.conversations,
);

/** Direct conversations, latest activity first. */
export const selectConversations = selectors.selectAll;

export const selectConversation = (state: ConversationsRootState, id: string) =>
	selectors.selectById(state, id) ?? null;

export const selectActors = (state: ConversationsRootState) => state.conversations.actors;

export const selectChatMe = (state: ConversationsRootState) => state.conversations.me;

export const selectConversationsLoaded = (state: ConversationsRootState) =>
	state.conversations.loaded;

/** The conversation between you and your own agent, and nobody else, if it exists. */
export const selectSelfConversation = createSelector(
	[selectConversations, selectChatMe],
	(all, me) =>
		(me &&
			all.find(
				(conversation) =>
					conversation.participantIds.length === 2 &&
					conversation.participantIds.includes(me.user.id) &&
					conversation.participantIds.includes(me.agent.id),
			)) ??
		null,
);
