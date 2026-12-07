import { configureStore } from "@reduxjs/toolkit";
import {
	type ActionContextRootState,
	actionContextReducer,
} from "@/core/store/action-context.slice";
import { type AppViewRootState, appViewReducer } from "@/core/store/app-view.slice";
import { type LayoutRootState, layoutReducer } from "@/core/store/layout.slice";
import { type NoticesRootState, noticesReducer } from "@/core/store/notices.slice";
import { type PickerRootState, pickerReducer } from "@/core/store/picker.slice";
import { type RequestsRootState, requestsReducer } from "@/core/store/requests.slice";
import { type SelectionRootState, selectionReducer } from "@/core/store/selection.slice";
import { type SidebarRootState, sidebarReducer } from "@/core/store/sidebar.slice";
import { type SyncRootState, syncReducer } from "@/core/store/sync.slice";
import { type ActivityRootState, activityReducer } from "@/features/activity";
import { type AgentRootState, agentReducer } from "@/features/agent";
import { type AuditRootState, auditReducer } from "@/features/audit";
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
	type DraftsRootState,
	draftsReducer,
	type HiddenThreadListsRootState,
	hiddenThreadListsReducer,
	type PendingMessagesRootState,
	type PeopleRootState,
	pendingMessagesReducer,
	peopleReducer,
} from "@/features/chat";
import { type CommandCentreRootState, commandCentreReducer } from "@/features/command-centre";
import { type HandoffsRootState, handoffsReducer } from "@/features/handoffs";
import {
	type AskConfirmationsRootState,
	askConfirmationsReducer,
	type InboxRootState,
	inboxReducer,
	type PendingAnswersRootState,
	pendingAnswersReducer,
} from "@/features/inbox";
import {
	type NotificationsRootState,
	notificationsReducer,
	type PushRootState,
	pushReducer,
} from "@/features/notifications";
import { type OnboardingRootState, onboardingReducer } from "@/features/onboarding";
import { type ProfilesRootState, profilesReducer } from "@/features/profiles";
import { type SearchRootState, searchReducer } from "@/features/search";
import { type ServerInfoRootState, serverInfoReducer } from "@/features/server-info";
import {
	type DevLoginRootState,
	devLoginReducer,
	type ProfileFormRootState,
	profileFormReducer,
	type SessionRootState,
	sessionReducer,
} from "@/features/session";
import { type SettingsRootState, settingsReducer } from "@/features/settings";
import { type SwarmsRootState, swarmsReducer } from "@/features/swarms";
import { type TasksRootState, tasksReducer } from "@/features/tasks";
import { type ThemeRootState, themeReducer } from "@/features/theme";
import { type ThreadOverviewRootState, threadOverviewReducer } from "@/features/thread-overview";
import { type UsageRootState, usageReducer } from "@/features/usage";
import { type WorkRootState, workReducer } from "@/features/work";

/**
 * Selectors take a slice-local root state (`ServerInfoRootState`, …). Naming them all here makes the store fail to
 * compile when a feature's reducer is missing.
 */
export type RootState = SyncRootState &
	AppViewRootState &
	NoticesRootState &
	RequestsRootState &
	ServerInfoRootState &
	SessionRootState &
	SettingsRootState &
	DevLoginRootState &
	ProfileFormRootState &
	ChannelsRootState &
	ThreadsRootState &
	MessagesRootState &
	ConversationsRootState &
	PeopleRootState &
	PendingMessagesRootState &
	DraftsRootState &
	HiddenThreadListsRootState &
	InboxRootState &
	AskConfirmationsRootState &
	PendingAnswersRootState &
	NotificationsRootState &
	PushRootState &
	ThemeRootState &
	AgentRootState &
	ProfilesRootState &
	SwarmsRootState &
	HandoffsRootState &
	SearchRootState &
	TasksRootState &
	ActivityRootState &
	ThreadOverviewRootState &
	OnboardingRootState &
	UsageRootState &
	AuditRootState &
	WorkRootState &
	ActionContextRootState &
	SelectionRootState &
	SidebarRootState &
	PickerRootState &
	LayoutRootState &
	CommandCentreRootState;

export function createAppStore() {
	return configureStore<RootState>({
		reducer: {
			sync: syncReducer,
			appView: appViewReducer,
			notices: noticesReducer,
			requests: requestsReducer,
			serverInfo: serverInfoReducer,
			session: sessionReducer,
			settings: settingsReducer,
			devLogin: devLoginReducer,
			profileForm: profileFormReducer,
			channels: channelsReducer,
			threads: threadsReducer,
			messages: messagesReducer,
			conversations: conversationsReducer,
			people: peopleReducer,
			pendingMessages: pendingMessagesReducer,
			drafts: draftsReducer,
			hiddenThreadLists: hiddenThreadListsReducer,
			inbox: inboxReducer,
			askConfirmations: askConfirmationsReducer,
			pendingAnswers: pendingAnswersReducer,
			notifications: notificationsReducer,
			push: pushReducer,
			theme: themeReducer,
			agent: agentReducer,
			profiles: profilesReducer,
			swarms: swarmsReducer,
			handoffs: handoffsReducer,
			search: searchReducer,
			tasks: tasksReducer,
			activity: activityReducer,
			threadOverview: threadOverviewReducer,
			onboarding: onboardingReducer,
			usage: usageReducer,
			audit: auditReducer,
			work: workReducer,
			actionContext: actionContextReducer,
			selection: selectionReducer,
			sidebar: sidebarReducer,
			picker: pickerReducer,
			layout: layoutReducer,
			commandCentre: commandCentreReducer,
		},
	});
}

export type AppStore = ReturnType<typeof createAppStore>;
