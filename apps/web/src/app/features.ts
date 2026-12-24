// Every feature, in one place: the composition root (`bootstrap.ts`) and the store (`store.ts`) iterate this list
// instead of naming each feature. Adding a feature is its import and one line below.
//
// Order is registration order. Where it matters it is stated:
// - shell first: its actions (`app.*`, `nav.*`, …) are the first in the registry, so they lead the command centre;
// - serverInfo before session: the session starts the event stream once bootstrap says where to resume;
// - settings, then the command centre (it lists the registry), then notifications last: a clicked notification opens its
//   thread through the `nav.open` action (`openPath`), which needs every action registered.
import type { ReducersMapObject } from "@reduxjs/toolkit";
import type { Feature } from "@/core/di/feature";
import { activityFeature } from "@/features/activity";
import { addressedFeature } from "@/features/addressed";
import { addressedSpecimensFeature } from "@/features/addressed-specimens";
import { agentFeature } from "@/features/agent";
import { anchoredCommentsFeature } from "@/features/anchored-comments";
import { asksFeature } from "@/features/asks";
import { auditFeature } from "@/features/audit";
import { cardsFeature } from "@/features/cards";
import { channelThreadsFeature } from "@/features/channel-threads";
import { channelsFeature } from "@/features/channels";
import { chatFeature } from "@/features/chat";
import { commandCentreFeature } from "@/features/command-centre";
import { commandResultsFeature } from "@/features/command-results";
import { commandRunsFeature } from "@/features/command-runs";
import { composerFeature } from "@/features/composer";
import { connectionsFeature } from "@/features/connections";
import { designsFeature } from "@/features/designs";
import { designsSpecimensFeature } from "@/features/designs-specimens";
import { diffCardFeature } from "@/features/diff-card";
import { diffCodeFeature } from "@/features/diff-code";
import { diffComparisonsFeature } from "@/features/diff-comparisons";
import { diffsFeature } from "@/features/diffs";
import { diffsSpecimensFeature } from "@/features/diffs-specimens";
import { directConversationsFeature } from "@/features/direct-conversations";
import { extensionsFeature } from "@/features/extensions";
import { handoffsFeature } from "@/features/handoffs";
import { hubCommandsFeature } from "@/features/hub-commands";
import { inboxFeature } from "@/features/inbox";
import { machinesFeature } from "@/features/machines";
import { machinesSpecimensFeature } from "@/features/machines-specimens";
import { markdownEditorSpecimensFeature } from "@/features/markdown-editor-specimens";
import { membersFeature } from "@/features/members";
import { messagesFeature } from "@/features/messages";
import { newThreadFeature } from "@/features/new-thread";
import { newThreadSpecimensFeature } from "@/features/new-thread-specimens";
import { noticesFeature } from "@/features/notices";
import { notificationsFeature } from "@/features/notifications";
import { onboardingFeature } from "@/features/onboarding";
import { onboardingProofFeature } from "@/features/onboarding-proof";
import { onboardingSpecimensFeature } from "@/features/onboarding-specimens";
import { orgFeature } from "@/features/org";
import { orgSpecimensFeature } from "@/features/org-specimens";
import { placementsFeature } from "@/features/placements";
import { profilesFeature } from "@/features/profiles";
import { pullRequestDiffsFeature } from "@/features/pull-request-diffs";
import { referenceTagSpecimensFeature } from "@/features/reference-tag-specimens";
import { referencesFeature } from "@/features/references";
import { reposFeature } from "@/features/repos";
import { scheduledListFeature } from "@/features/scheduled-list";
import { scheduledMessagesFeature } from "@/features/scheduled-messages";
import { scheduledMessagesSpecimensFeature } from "@/features/scheduled-messages-specimens";
import { searchFeature } from "@/features/search";
import { serverInfoFeature } from "@/features/server-info";
import { sessionFeature } from "@/features/session";
import { settingsFeature } from "@/features/settings";
import { shellFeature } from "@/features/shell";
import { spacesFeature } from "@/features/spaces";
import { splitButtonSpecimensFeature } from "@/features/split-button-specimens";
import { starsFeature } from "@/features/stars";
import { swarmsFeature } from "@/features/swarms";
import { themeFeature } from "@/features/theme";
import { threadLifecycleFeature } from "@/features/thread-lifecycle";
import { threadOverviewFeature } from "@/features/thread-overview";
import { threadsFeature } from "@/features/threads";
import { usageFeature } from "@/features/usage";
import { visualizationFeature } from "@/features/visualization";
import { workFeature } from "@/features/work";

export const features = [
	shellFeature,
	serverInfoFeature,
	noticesFeature,
	// A diff's keys (`j`/`k`/`n`/`x`/`f`…) win over the thread's (`channels` has `f`) and an ask's while a diff is on screen
	// (core/actions/action-contexts.ts): they register before those.
	diffsFeature,
	diffComparisonsFeature,
	pullRequestDiffsFeature,
	anchoredCommentsFeature,
	diffCodeFeature,
	diffCardFeature,
	diffsSpecimensFeature,
	sessionFeature,
	channelsFeature,
	starsFeature,
	channelThreadsFeature,
	inboxFeature,
	scheduledMessagesFeature,
	scheduledListFeature,
	referenceTagSpecimensFeature,
	scheduledMessagesSpecimensFeature,
	splitButtonSpecimensFeature,
	asksFeature,
	cardsFeature,
	designsFeature,
	designsSpecimensFeature,
	machinesFeature,
	machinesSpecimensFeature,
	markdownEditorSpecimensFeature,
	onboardingProofFeature,
	onboardingSpecimensFeature,
	addressedFeature,
	addressedSpecimensFeature,
	composerFeature,
	// The conversation actions, then the spaces', messages', threads' and chat's: the order the command centre lists them in.
	directConversationsFeature,
	spacesFeature,
	messagesFeature,
	threadsFeature,
	chatFeature,
	commandResultsFeature,
	newThreadFeature,
	newThreadSpecimensFeature,
	commandRunsFeature,
	threadLifecycleFeature,
	agentFeature,
	profilesFeature,
	extensionsFeature,
	hubCommandsFeature,
	swarmsFeature,
	handoffsFeature,
	reposFeature,
	connectionsFeature,
	membersFeature,
	orgFeature,
	orgSpecimensFeature,
	placementsFeature,
	searchFeature,
	activityFeature,
	threadOverviewFeature,
	referencesFeature,
	usageFeature,
	visualizationFeature,
	auditFeature,
	workFeature,
	onboardingFeature,
	themeFeature,
	settingsFeature,
	commandCentreFeature,
	notificationsFeature,
] as const satisfies readonly Feature<ReducersMapObject>[];

type UnionToIntersection<U> = (U extends unknown ? (arg: U) => void : never) extends (
	arg: infer I,
) => void
	? I
	: never;

/** The reducers of every feature, by state key (`RootState` in `store.ts` is derived from this). */
export type FeatureReducers = UnionToIntersection<
	NonNullable<(typeof features)[number]["reducers"]>
>;

/** Every feature's reducers in one map; a state key two features share throws. */
export function featureReducers(): FeatureReducers {
	const merged: ReducersMapObject = {};
	for (const feature of features) {
		for (const [key, reducer] of Object.entries(feature.reducers ?? {})) {
			if (Object.hasOwn(merged, key)) {
				throw new Error(`state key defined twice: ${key} (feature ${feature.name})`);
			}
			merged[key] = reducer as ReducersMapObject[string];
		}
	}
	return merged as FeatureReducers;
}
