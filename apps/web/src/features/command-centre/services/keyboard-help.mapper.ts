import type { ActionDefinition } from "@/core/actions/action";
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
	ask: "keyboard.where.ask",
	composer: "keyboard.where.composer",
	"composer-ask": "keyboard.where.composerAsk",
	"composer-repo": "keyboard.where.composerRepo",
	"sub-agent": "keyboard.where.subAgent",
	settings: "keyboard.where.settings",
	"pending-answer": "keyboard.where.pendingAnswer",
	visualization: "keyboard.where.visualization",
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

/** Every action and its keys, global ones first, then each context's, in registration order. */
export function toKeyboardHelpSections(
	actions: readonly ActionDefinition[],
	sequenceOf: (id: string) => readonly string[] | null,
	mac: boolean,
): KeyboardHelpSectionViewModel[] {
	const wheres = [...new Set(["global", ...actions.map((action) => action.where)])];
	return wheres
		.map((where) => ({
			where,
			label: whereLabel(where),
			rows: actions
				.filter((action) => action.where === where)
				.map((action) => ({
					id: action.id,
					label: translate(action.label),
					keys: keyCaps(sequenceOf(action.id), mac),
				})),
		}))
		.filter((section) => section.rows.length > 0);
}
