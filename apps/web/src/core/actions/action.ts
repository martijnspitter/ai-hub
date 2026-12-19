// Actions (ADR-0033, part 4): everything a person can do, registered once. An action holds no logic: it names the one
// command it creates from its context, and running it means executing that command on the command bus, exactly as a
// button's click would. `lint/architecture.test.ts` fails when an action does anything else.

import type { AnyCommand } from "../commands/command";
import type { TranslationKey } from "../i18n/translate";
import type { ActionGroup } from "./action-groups";

/** Where an action applies: everywhere, or while a view that publishes this context is on screen. */
type ActionWhere = "global" | (string & {});

/**
 * What is going on right now: the contexts of the views on screen (`"thread"`, `"ask"`) and the values they publish
 * (the open thread, the selected ask). Views publish it with `PublishActionContextCommand`; it ends with the view.
 */
export interface ActionContext {
	readonly contexts: readonly string[];
	readonly data: Readonly<Record<string, string>>;
}

export const emptyActionContext: ActionContext = { contexts: [], data: {} };

/** The context of an action a button runs: no view context, just the values the action's command needs. */
export function contextOf(data: Readonly<Record<string, string>>): ActionContext {
	return { contexts: [], data };
}

export interface ActionDefinition {
	/** `area.verb`, the same everywhere (keybinding storage, the command centre, the help overlay). */
	readonly id: string;
	readonly label: TranslationKey;
	/** What it is about: the subheading in the command centre and the section in the keyboard help. */
	readonly group: ActionGroup;
	readonly where: ActionWhere;
	/** Default keybinding: chords like `g i`, `mod+k`, `escape`. See `shared/lib/chord.ts`. */
	readonly keybinding?: string;
	/**
	 * The binding also fires while the person types in a field (`mod+k`). A context's name instead of `true` limits it to
	 * while that context is on screen: the field being typed in is the one that context's view publishes, not any field
	 * (`⌘↵` in a diff's comment box asks your agent; in the thread's composer it sends the message, #444).
	 */
	readonly whileTyping?: boolean | string;
	/**
	 * The id of an action whose key this one takes while it is available: both may bind the same keys, and when both can
	 * run the one that overrides wins (`⌘↵` sends the open comment box of a diff, not the thread's composer, #444).
	 */
	readonly overrides?: string;
	/** The one command this action creates from the context, or null when the context lacks what it needs. */
	readonly command: (context: ActionContext) => AnyCommand | null;
}

/** Declares an action (identity, for the types). */
export function defineAction(definition: ActionDefinition): ActionDefinition {
	return definition;
}

/** Whether the action's keys fire while the person types in a field, in `context`. */
export function firesWhileTyping(action: ActionDefinition, context: ActionContext): boolean {
	const { whileTyping } = action;
	return typeof whileTyping === "string" ? context.contexts.includes(whileTyping) : !!whileTyping;
}

/** Whether the action applies in `context` and its command can be created from it. */
export function isAvailable(action: ActionDefinition, context: ActionContext): boolean {
	return (
		(action.where === "global" || context.contexts.includes(action.where)) &&
		action.command(context) !== null
	);
}
