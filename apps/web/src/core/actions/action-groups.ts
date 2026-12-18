// What an action is about (the subheadings of the command centre and the sections of the keyboard help). `where` says
// when an action applies; its group says what it is about. Groups, labels and order live here once: the command
// centre, the keyboard help and `docs/design/actions.md` all read them. A new group gets its place in `actionGroups`.

import type { TranslationKey } from "../i18n/translate";

export type ActionGroup =
	| "navigation"
	| "thread"
	| "channel"
	| "inbox"
	| "scheduled"
	| "designs"
	| "diff"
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
	"scheduled",
	"designs",
	"diff",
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
	scheduled: "actionGroup.scheduled",
	designs: "actionGroup.designs",
	diff: "actionGroup.diff",
	agent: "actionGroup.agent",
	extensions: "actionGroup.extensions",
	composer: "actionGroup.composer",
	preferences: "actionGroup.preferences",
	app: "actionGroup.app",
};

export function actionGroupLabel(group: ActionGroup): TranslationKey {
	return labels[group];
}

/**
 * Where a person is: the one thing a page publishes besides its contexts (`usePlace`). It decides which group of the
 * command centre comes first and which actions win a tie while typing. `direct` is a direct conversation.
 */
export type ActionPlace =
	| "thread"
	| "channel"
	| "direct"
	| "inbox"
	| "scheduled"
	| "design"
	| "diff"
	| "agent"
	| "settings"
	| "swarms"
	| "work";

/**
 * The groups that belong to each place: the one place where groups and places meet. A place's section lists the
 * runnable actions of these groups whatever their `where` (mute the channel is `global` and still about the channel).
 */
export const placeGroups: Readonly<Record<ActionPlace, readonly ActionGroup[]>> = {
	thread: ["thread"],
	channel: ["channel"],
	direct: ["channel"],
	inbox: ["inbox"],
	scheduled: ["scheduled"],
	design: ["designs"],
	diff: ["diff"],
	agent: ["agent"],
	settings: ["preferences"],
	swarms: ["agent"],
	work: ["agent"],
};

const placeLabels: Readonly<Record<ActionPlace, TranslationKey>> = {
	thread: "actionPlace.thread",
	channel: "actionPlace.channel",
	direct: "actionPlace.direct",
	inbox: "actionPlace.inbox",
	scheduled: "actionPlace.scheduled",
	design: "actionPlace.design",
	diff: "actionPlace.diff",
	agent: "actionPlace.agent",
	settings: "actionPlace.settings",
	swarms: "actionPlace.swarms",
	work: "actionPlace.work",
};

/** The section's title: "This thread", "This channel", "Inbox"… */
export function actionPlaceLabel(place: ActionPlace): TranslationKey {
	return placeLabels[place];
}

/** The keys of the action context's data that carry the place (`usePlace` publishes them). */
export const placeKey = "place";
export const parentPlaceKey = "parentPlace";

const places = Object.keys(placeGroups);

function asPlace(value: string | undefined): ActionPlace | null {
	return value !== undefined && places.includes(value) ? (value as ActionPlace) : null;
}

/** The place the page published, and the one around it (a thread inside a channel), or none. */
export function placesOf(data: Readonly<Record<string, string>>): {
	readonly place: ActionPlace | null;
	readonly parent: ActionPlace | null;
} {
	return { place: asPlace(data[placeKey]), parent: asPlace(data[parentPlaceKey]) };
}
