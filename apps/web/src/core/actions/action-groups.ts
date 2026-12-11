// What an action is about (the subheadings of the command centre and the sections of the keyboard help). `where` says
// when an action applies; its group says what it is about. Groups, labels and order live here once: the command
// centre, the keyboard help and `docs/design/actions.md` all read them. A new group gets its place in `actionGroups`.

import type { TranslationKey } from "../i18n/translate";

export type ActionGroup =
	| "navigation"
	| "thread"
	| "channel"
	| "inbox"
	| "agent"
	| "extensions"
	| "composer"
	| "preferences"
	| "app";

/** In the order the command centre and the keyboard help list them. */
export const actionGroups: readonly ActionGroup[] = [
	"navigation",
	"thread",
	"channel",
	"inbox",
	"agent",
	"extensions",
	"composer",
	"preferences",
	"app",
];

const labels: Readonly<Record<ActionGroup, TranslationKey>> = {
	navigation: "actionGroup.navigation",
	thread: "actionGroup.thread",
	channel: "actionGroup.channel",
	inbox: "actionGroup.inbox",
	agent: "actionGroup.agent",
	extensions: "actionGroup.extensions",
	composer: "actionGroup.composer",
	preferences: "actionGroup.preferences",
	app: "actionGroup.app",
};

export function actionGroupLabel(group: ActionGroup): TranslationKey {
	return labels[group];
}
