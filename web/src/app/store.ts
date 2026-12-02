import { configureStore } from "@reduxjs/toolkit";
import { type NoticesRootState, noticesReducer } from "@/core/store/notices.slice";
import { type SyncRootState, syncReducer } from "@/core/store/sync.slice";
import { type AgentRootState, agentReducer } from "@/features/agent";
import {
	type ChannelsRootState,
	channelsReducer,
	type MessagesRootState,
	messagesReducer,
	type ThreadsRootState,
	threadsReducer,
} from "@/features/channels";
import {
	type ConversationsRootState,
	conversationsReducer,
	type PendingMessagesRootState,
	type PeopleRootState,
	pendingMessagesReducer,
	peopleReducer,
} from "@/features/chat";
import { type InboxRootState, inboxReducer } from "@/features/inbox";
import { type NotificationsRootState, notificationsReducer } from "@/features/notifications";
import { type ServerInfoRootState, serverInfoReducer } from "@/features/server-info";
import { type SessionRootState, sessionReducer } from "@/features/session";

/**
 * Selectors take a slice-local root state (`ServerInfoRootState`, …). Naming them all here makes the store fail to
 * compile when a feature's reducer is missing.
 */
export type RootState = SyncRootState &
	NoticesRootState &
	ServerInfoRootState &
	SessionRootState &
	ChannelsRootState &
	ThreadsRootState &
	MessagesRootState &
	ConversationsRootState &
	PeopleRootState &
	PendingMessagesRootState &
	InboxRootState &
	NotificationsRootState &
	AgentRootState;

export function createAppStore() {
	return configureStore<RootState>({
		reducer: {
			sync: syncReducer,
			notices: noticesReducer,
			serverInfo: serverInfoReducer,
			session: sessionReducer,
			channels: channelsReducer,
			threads: threadsReducer,
			messages: messagesReducer,
			conversations: conversationsReducer,
			people: peopleReducer,
			pendingMessages: pendingMessagesReducer,
			inbox: inboxReducer,
			notifications: notificationsReducer,
			agent: agentReducer,
		},
	});
}

export type AppStore = ReturnType<typeof createAppStore>;
