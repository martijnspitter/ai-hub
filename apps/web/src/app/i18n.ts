// The one English bundle: core's keys plus every feature's own (`features/<name>/i18n/en.ts`). `TranslationKey` is
// the union of all their literal keys, so a typo is still a compile error. A key defined twice throws here, at startup
// (and in the i18n test). Adding a feature's copy is one import and one line below.
import { en as core } from "@/core/i18n/en";
import { mergeTranslations, registerTranslations } from "@/core/i18n/translate";
import { en as activity } from "@/features/activity/i18n/en";
import { en as addressed } from "@/features/addressed/i18n/en";
import { en as addressedSpecimens } from "@/features/addressed-specimens/i18n/en";
import { en as agent } from "@/features/agent/i18n/en";
import { en as anchoredComments } from "@/features/anchored-comments/i18n/en";
import { en as asks } from "@/features/asks/i18n/en";
import { en as audit } from "@/features/audit/i18n/en";
import { en as cards } from "@/features/cards/i18n/en";
import { en as channelThreads } from "@/features/channel-threads/i18n/en";
import { en as channels } from "@/features/channels/i18n/en";
import { en as chat } from "@/features/chat/i18n/en";
import { en as commandCentre } from "@/features/command-centre/i18n/en";
import { en as commandResults } from "@/features/command-results/i18n/en";
import { en as commandRuns } from "@/features/command-runs/i18n/en";
import { en as composer } from "@/features/composer/i18n/en";
import { en as connections } from "@/features/connections/i18n/en";
import { en as designs } from "@/features/designs/i18n/en";
import { en as designsSpecimens } from "@/features/designs-specimens/i18n/en";
import { en as diffCard } from "@/features/diff-card/i18n/en";
import { en as diffCode } from "@/features/diff-code/i18n/en";
import { en as diffComparisons } from "@/features/diff-comparisons/i18n/en";
import { en as diffs } from "@/features/diffs/i18n/en";
import { en as diffsSpecimens } from "@/features/diffs-specimens/i18n/en";
import { en as directConversations } from "@/features/direct-conversations/i18n/en";
import { en as extensions } from "@/features/extensions/i18n/en";
import { en as handoffs } from "@/features/handoffs/i18n/en";
import { en as hubCommands } from "@/features/hub-commands/i18n/en";
import { en as inbox } from "@/features/inbox/i18n/en";
import { en as machines } from "@/features/machines/i18n/en";
import { en as machinesSpecimens } from "@/features/machines-specimens/i18n/en";
import { en as markdownEditorSpecimens } from "@/features/markdown-editor-specimens/i18n/en";
import { en as members } from "@/features/members/i18n/en";
import { en as messages } from "@/features/messages/i18n/en";
import { en as newThread } from "@/features/new-thread/i18n/en";
import { en as newThreadSpecimens } from "@/features/new-thread-specimens/i18n/en";
import { en as notices } from "@/features/notices/i18n/en";
import { en as notifications } from "@/features/notifications/i18n/en";
import { en as onboarding } from "@/features/onboarding/i18n/en";
import { en as onboardingProof } from "@/features/onboarding-proof/i18n/en";
import { en as onboardingSpecimens } from "@/features/onboarding-specimens/i18n/en";
import { en as org } from "@/features/org/i18n/en";
import { en as orgSpecimens } from "@/features/org-specimens/i18n/en";
import { en as placements } from "@/features/placements/i18n/en";
import { en as profiles } from "@/features/profiles/i18n/en";
import { en as pullRequestDiffs } from "@/features/pull-request-diffs/i18n/en";
import { en as referenceTagSpecimens } from "@/features/reference-tag-specimens/i18n/en";
import { en as references } from "@/features/references/i18n/en";
import { en as repos } from "@/features/repos/i18n/en";
import { en as scheduledList } from "@/features/scheduled-list/i18n/en";
import { en as scheduledMessages } from "@/features/scheduled-messages/i18n/en";
import { en as scheduledMessagesSpecimens } from "@/features/scheduled-messages-specimens/i18n/en";
import { en as search } from "@/features/search/i18n/en";
import { en as serverInfo } from "@/features/server-info/i18n/en";
import { en as session } from "@/features/session/i18n/en";
import { en as settings } from "@/features/settings/i18n/en";
import { en as shell } from "@/features/shell/i18n/en";
import { en as spaces } from "@/features/spaces/i18n/en";
import { en as splitButtonSpecimens } from "@/features/split-button-specimens/i18n/en";
import { en as stars } from "@/features/stars/i18n/en";
import { en as swarms } from "@/features/swarms/i18n/en";
import { en as theme } from "@/features/theme/i18n/en";
import { en as threadLifecycle } from "@/features/thread-lifecycle/i18n/en";
import { en as threadOverview } from "@/features/thread-overview/i18n/en";
import { en as threads } from "@/features/threads/i18n/en";
import { en as usage } from "@/features/usage/i18n/en";
import { en as visualization } from "@/features/visualization/i18n/en";
import { en as work } from "@/features/work/i18n/en";
import { en as workshop } from "@/features/workshop/i18n/en";

export const translations = mergeTranslations(
	core,
	activity,
	addressed,
	addressedSpecimens,
	agent,
	audit,
	asks,
	cards,
	channels,
	channelThreads,
	chat,
	directConversations,
	spaces,
	messages,
	threads,
	composer,
	commandCentre,
	commandResults,
	commandRuns,
	connections,
	members,
	handoffs,
	threadLifecycle,
	inbox,
	newThread,
	newThreadSpecimens,
	notices,
	notifications,
	onboarding,
	org,
	orgSpecimens,
	profiles,
	extensions,
	hubCommands,
	placements,
	repos,
	scheduledList,
	designs,
	diffs,
	diffComparisons,
	pullRequestDiffs,
	anchoredComments,
	diffCard,
	diffCode,
	diffsSpecimens,
	designsSpecimens,
	onboardingProof,
	onboardingSpecimens,
	machines,
	machinesSpecimens,
	markdownEditorSpecimens,
	scheduledMessages,
	referenceTagSpecimens,
	scheduledMessagesSpecimens,
	splitButtonSpecimens,
	search,
	serverInfo,
	session,
	settings,
	shell,
	stars,
	swarms,
	theme,
	threadOverview,
	references,
	usage,
	visualization,
	work,
	workshop,
);

type Translations = typeof translations;

declare module "@/core/i18n/translate" {
	interface TranslationCatalog extends Translations {}
}

registerTranslations(translations);
