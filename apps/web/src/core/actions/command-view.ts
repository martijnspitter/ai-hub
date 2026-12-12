// Command views (ADR-0033, the drill-down, #403): a command that needs the person to choose from a list, or narrow one,
// before it can run pushes a view into the command centre instead of opening a page. A feature declares its view next to
// its actions and registers it through its `index.ts`; the command centre owns the stack, the search bar, the list, the
// accessory dropdown, the detail pane and the action panel. Everything a person does in a view is an action
// (`actionId` + the data its command needs), so a click, `↵`, `⌘↵` and the action panel all run the same command.

import type { ComponentType } from "react";
import { createToken } from "../di/container";
import type { TranslationKey } from "../i18n/translate";

/** An action an item offers: which registered action, and the values its command needs. */
export interface CommandItemAction {
	readonly actionId: string;
	readonly data: Readonly<Record<string, string>>;
	/** What the action panel (`⌘K`) calls it. */
	readonly label: TranslationKey;
	/** The command centre stays open (and in its view) after it ran. Default: it closes. */
	readonly stays?: boolean;
}

/** One row of a view. */
export interface CommandViewItem {
	readonly id: string;
	readonly label: string;
	/** The second line. */
	readonly hint?: string;
	/** `↵` runs the primary, `⌘↵` the secondary; `⌘K` lists `more` after those two. */
	readonly actions: {
		readonly primary: CommandItemAction;
		readonly secondary?: CommandItemAction;
		readonly more?: readonly CommandItemAction[];
	};
	/** What the view's detail pane needs to show this item (ids and the like). */
	readonly detail?: Readonly<Record<string, string>>;
}

/** A piece of the query shown as a chip in the search bar, with the query that is left without it. */
interface CommandViewChip {
	readonly key: string;
	readonly label: string;
	readonly withoutQuery: string;
}

export interface CommandViewOption {
	readonly id: string;
	readonly label: string;
}

/**
 * What a view's source answers for the current query and accessory. `idle` is a remote view with nothing typed yet.
 * A local view never loads: the command centre filters its items.
 */
export interface CommandViewData {
	readonly state: "idle" | "loading" | "ready" | "failed";
	readonly items: readonly CommandViewItem[];
	readonly chips?: readonly CommandViewChip[];
	/** The accessory dropdown's options (the first is the "everything" one), when the view has an accessory. */
	readonly options?: readonly CommandViewOption[];
}

export interface CommandViewInput {
	readonly query: string;
	/** The chosen accessory option (the view's default until the person picks one). */
	readonly accessory: string;
}

export interface CommandViewDefinition {
	/** `area.name`, the id `commandCentre.open` and `push` take. */
	readonly id: string;
	/** The breadcrumb in the search bar. */
	readonly title: TranslationKey;
	readonly placeholder: TranslationKey;
	/**
	 * Where the items come from. `local`: the view lists everything and the command centre filters it as the person types
	 * (fuzzy). `remote`: the view's own source answers the query (server side, debounced and cancellable); no filtering.
	 */
	readonly source: "local" | "remote";
	/**
	 * The view survives closing the command centre (#648): `⌘K` again within 90 seconds lands in it. Default false: a view
	 * that reads the action context of what is on screen (a thread to link, a handoff) would act on the wrong one after
	 * the person moved. Restoring drops non-resumable views from the top down.
	 */
	readonly resumable?: boolean;
	/** An optional dropdown beside the search bar; its options come with the data. */
	readonly accessory?: { readonly label: TranslationKey; readonly defaultOption: string };
	/** The detail pane for the highlighted item, shown when the screen is wide enough. */
	readonly Detail?: ComponentType<{ readonly item: CommandViewItem }>;
	/** What the view says when it has nothing to list, is loading, or failed. `{query}` is the typed text. */
	readonly states: {
		readonly idle?: { readonly title: TranslationKey; readonly help: readonly TranslationKey[] };
		readonly empty: TranslationKey;
		readonly loading: TranslationKey;
		readonly failed: TranslationKey;
	};
	/**
	 * The view's items for the input: a hook (a feature's use case) that reads the feature's own source. The command
	 * centre calls it while the view is on top of the stack, and only then.
	 */
	readonly useItems: (input: CommandViewInput) => CommandViewData;
}

/** Declares a view (identity, for the types). */
export function defineCommandView(definition: CommandViewDefinition): CommandViewDefinition {
	return definition;
}

/**
 * A view that is a form, not a list (the argument form of an extension's command): it replaces the search bar and the rows
 * with its own body. `param` is what the push that opened it carried (`<extension>/<command>`). It acts on what is on
 * screen behind the command centre, so it is never resumed.
 */
export interface CommandFormDefinition {
	readonly id: string;
	/** The breadcrumb, for the registry's sake; the form draws its own header. */
	readonly title: TranslationKey;
	readonly resumable?: false;
	readonly Form: ComponentType<{ readonly param: string }>;
}

/** Declares a form view (identity, for the types). */
export function defineCommandForm(definition: CommandFormDefinition): CommandFormDefinition {
	return definition;
}

/** A view of the command centre: a list the person narrows, or a form. */
export type AnyCommandView = CommandViewDefinition | CommandFormDefinition;

export const CommandViewRegistryToken = createToken<CommandViewRegistry>("CommandViewRegistry");

/** Every view, registered once; a duplicate id is a wiring bug. */
export class CommandViewRegistry {
	readonly #views = new Map<string, AnyCommandView>();

	register(...views: readonly AnyCommandView[]): this {
		for (const view of views) {
			if (this.#views.has(view.id)) {
				throw new Error(`command views: ${view.id} is already registered`);
			}
			this.#views.set(view.id, view);
		}
		return this;
	}

	get(id: string): AnyCommandView | undefined {
		return this.#views.get(id);
	}

	all(): readonly AnyCommandView[] {
		return [...this.#views.values()];
	}
}
