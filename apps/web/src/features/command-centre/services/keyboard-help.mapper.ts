import type { ActionDefinition } from "@/core/actions/action";
import {
	type ActionGroup,
	type ActionPlace,
	actionGroupLabel,
	actionGroups,
	placeGroups,
} from "@/core/actions/action-groups";
import { type TranslationKey, translate } from "@/core/i18n/translate";
import { formatBinding } from "@/shared/lib/chord";
import type { KeyboardHelpSectionViewModel } from "../types/command-centre.types";

/** What each context reads as. A new context needs its label here (a test fails without it). */
const whereLabels: Readonly<Record<string, TranslationKey>> = {
	global: "keyboard.where.global",
	narrow: "keyboard.where.narrow",
	thread: "keyboard.where.thread",
	channel: "keyboard.where.channel",
	list: "keyboard.where.list",
	"list-preview": "keyboard.where.listPreview",
	"sidebar-row": "keyboard.where.sidebarRow",
	"thread-row": "keyboard.where.threadRow",
	swarms: "keyboard.where.swarms",
	"agent-panel": "keyboard.where.agentPanel",
	grant: "keyboard.where.grant",
	member: "keyboard.where.member",
	"own-session": "keyboard.where.ownSession",
	"work-session": "keyboard.where.workSession",
	"inbox-item": "keyboard.where.inboxItem",
	"scheduled-message": "keyboard.where.scheduledMessage",
	"design-viewer": "keyboard.where.designViewer",
	diff: "keyboard.where.diff",
	ask: "keyboard.where.ask",
	composer: "keyboard.where.composer",
	"composer-ask": "keyboard.where.composerAsk",
	"sub-agent": "keyboard.where.subAgent",
	settings: "keyboard.where.settings",
	"pending-answer": "keyboard.where.pendingAnswer",
	visualization: "keyboard.where.visualization",
	"pull-request": "keyboard.where.pullRequest",
	commit: "keyboard.where.commit",
	"command-form": "keyboard.where.commandForm",
	"new-thread": "keyboard.where.newThread",
};

export function hasWhereLabel(where: string): boolean {
	return Object.hasOwn(whereLabels, where);
}

export function whereLabel(where: string): string {
	const key = whereLabels[where];
	return key ? translate(key) : where;
}

/** The keys of an action as key caps, one per chord; none when it has no binding. */
export function keyCaps(sequence: readonly string[] | null, mac: boolean): string[] {
	return sequence ? formatBinding(sequence.join(" "), mac) : [];
}

/** Every action and its keys, one section per group in the order of the command centre (the place's group first); a row says where its keys work when that isn't everywhere. */
export function toKeyboardHelpSections(
	actions: readonly ActionDefinition[],
	sequenceOf: (id: string) => readonly string[] | null,
	mac: boolean,
	place: ActionPlace | null = null,
): KeyboardHelpSectionViewModel[] {
	// The help opens on the place's section: its groups come first.
	const first: readonly ActionGroup[] = place ? placeGroups[place] : [];
	return [...first, ...actionGroups.filter((group) => !first.includes(group))]
		.map((group) => ({
			group,
			label: translate(actionGroupLabel(group)),
			rows: actions
				.filter((action) => action.group === group)
				.map((action) => ({
					id: action.id,
					label: translate(action.label),
					keys: keyCaps(sequenceOf(action.id), mac),
					where: action.where === "global" ? "" : whereLabel(action.where),
				})),
		}))
		.filter((section) => section.rows.length > 0);
}
