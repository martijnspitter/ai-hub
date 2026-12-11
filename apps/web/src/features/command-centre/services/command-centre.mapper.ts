import type { ActionDefinition } from "@/core/actions/action";
import { type ActionGroup, actionGroupLabel, actionGroups } from "@/core/actions/action-groups";
import { translate } from "@/core/i18n/translate";
import type { CatalogCommand } from "@/features/extensions";
import { fuzzyScore } from "@/shared/lib/fuzzy";
import type {
	CommandCentreGroupViewModel,
	CommandCentreItemViewModel,
	Place,
} from "../types/command-centre.types";
import { keyCaps, whereLabel } from "./keyboard-help.mapper";

export interface CommandCentreInput {
	/** The actions that apply and can run now. */
	readonly actions: readonly ActionDefinition[];
	readonly sequenceOf: (id: string) => readonly string[] | null;
	readonly places: readonly Place[];
	/** The commands of the person's linked extensions (#668): the Extensions group. */
	readonly commands?: readonly CatalogCommand[];
	/** A thread is on screen: a command without arguments runs in it at once, otherwise its form opens. */
	readonly inThread?: boolean;
	/** Item ids the person ran lately, latest first. */
	readonly recents: readonly string[];
	readonly query: string;
	readonly mac: boolean;
}

/** Places shown without a search, and at most for one. */
const maxPlacesIdle = 8;
const maxPlacesFound = 12;

interface Scored {
	readonly item: CommandCentreItemViewModel;
	readonly score: number;
}

/** The action the typed text replaces with a row of its own at the end of the list. */
const searchActionId = "search.open";

const actionId = (action: ActionDefinition) => `action:${action.id}`;

/**
 * The groups of what is on screen: those with an available action that is not global (Thread in a thread, Channel in a
 * channel, Inbox and asks in the inbox), in the fixed order. The idle root lists them right after the recent items.
 */
export function onScreenGroups(actions: readonly ActionDefinition[]): ActionGroup[] {
	const present = new Set(
		actions.filter((action) => action.where !== "global").map((action) => action.group),
	);
	return actionGroups.filter((group) => present.has(group));
}

/**
 * What the command centre lists. Without a search: the recent items, the groups of what is on screen, the other
 * groups in their fixed order, then a few places. With one: a single list of the actions and places that fuzzy-match,
 * best first (each row's hint says its group), then one row that searches threads for the text (a command, not a
 * result: the root never lists search results).
 */
export function toCommandCentreGroups(input: CommandCentreInput): CommandCentreGroupViewModel[] {
	const {
		actions,
		sequenceOf,
		places,
		recents,
		query,
		mac,
		commands = [],
		inThread = false,
	} = input;
	const actionItem = (action: ActionDefinition): CommandCentreItemViewModel => ({
		id: actionId(action),
		label: translate(action.label),
		hint:
			query.trim() === ""
				? action.where === "global"
					? ""
					: whereLabel(action.where)
				: action.where === "global"
					? translate(actionGroupLabel(action.group))
					: translate("commandCentre.actionHint", {
							area: translate(actionGroupLabel(action.group)),
							where: whereLabel(action.where),
						}),
		keys: keyCaps(sequenceOf(action.id), mac),
	});
	const placeItem = (place: Place): CommandCentreItemViewModel => ({
		id: place.id,
		label: place.label,
		hint:
			place.hint === ""
				? translate(`commandCentre.kind.${place.kind}`)
				: translate("commandCentre.placeHint", {
						kind: translate(`commandCentre.kind.${place.kind}`),
						where: place.hint,
					}),
		keys: [],
	});
	// A command with arguments, or none and no thread to run in, opens its form; the form says what is missing.
	const commandItem = (command: CatalogCommand): CommandCentreItemViewModel => ({
		id: `extension:${command.args.length === 0 && inThread ? "run" : "form"}:${command.extensionId}/${command.id}`,
		label: command.title,
		hint: translate("commandCentre.commandHint", {
			id: command.id,
			extension: command.extensionName,
		}),
		keys: [],
	});
	const group = (
		value: string,
		label: string,
		items: readonly CommandCentreItemViewModel[],
	): CommandCentreGroupViewModel[] => (items.length === 0 ? [] : [{ value, label, items }]);

	if (query.trim() !== "") {
		const found = <T>(
			list: readonly T[],
			toItem: (value: T) => CommandCentreItemViewModel,
			hintOf: (value: T) => string,
			limit: number,
		): Scored[] =>
			list
				.map((value): Scored | null => {
					const item = toItem(value);
					const byLabel = fuzzyScore(query, item.label);
					const byHint = fuzzyScore(query, hintOf(value));
					const score = Math.max(byLabel ?? Number.NEGATIVE_INFINITY, (byHint ?? -1e9) - 3);
					return byLabel === null && byHint === null ? null : { item, score };
				})
				.filter((scored): scored is Scored => scored !== null)
				.sort((a, b) => b.score - a.score)
				.slice(0, limit);
		// One list, best match first whatever it is, so enter runs the best match.
		const ranked = [
			// "Search threads…" would repeat the row that ends the list, and could not carry the text.
			...found(
				actions.filter((action) => action.id !== searchActionId),
				actionItem,
				() => "",
				actions.length,
			),
			...found(
				commands,
				commandItem,
				(command) => `/${command.id} ${command.extensionName} ${command.description}`,
				commands.length,
			),
			...found(places, placeItem, (place) => place.hint, maxPlacesFound),
		]
			.sort((a, b) => b.score - a.score)
			.map((entry) => entry.item);
		return [
			...group("found", "", ranked),
			{
				value: "search",
				label: "",
				items: [
					{
						id: `search:${query.trim()}`,
						label: translate("commandCentre.searchThreads", { query: query.trim() }),
						hint: "",
						keys: [],
					},
				],
			},
		];
	}

	const items = new Map<string, CommandCentreItemViewModel>([
		...actions.map((action) => [actionId(action), actionItem(action)] as const),
		...commands.map((command) => [commandItem(command).id, commandItem(command)] as const),
		...places.map((place) => [place.id, placeItem(place)] as const),
	]);
	const used = new Set<string>();
	const take = (ids: readonly string[]) =>
		ids.flatMap((id) => {
			const item = items.get(id);
			if (!item || used.has(id)) {
				return [];
			}
			used.add(id);
			return [item];
		});
	const recent = take(recents);
	const onScreen = onScreenGroups(actions);
	const order = [...onScreen, ...actionGroups.filter((name) => !onScreen.includes(name))];
	const byGroup = order.flatMap((name) =>
		group(name, translate(actionGroupLabel(name)), [
			...take(actions.filter((action) => action.group === name).map(actionId)),
			...(name === "extensions" ? take(commands.map((command) => commandItem(command).id)) : []),
		]),
	);
	const somePlaces = take(places.map((place) => place.id)).slice(0, maxPlacesIdle);
	return [
		...group("recent", translate("commandCentre.group.recent"), recent),
		...byGroup,
		...group("places", translate("commandCentre.group.places"), somePlaces),
	];
}
