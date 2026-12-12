import type { ActionDefinition } from "@/core/actions/action";
import {
	type ActionGroup,
	type ActionPlace,
	actionGroupLabel,
	actionGroups,
	actionPlaceLabel,
	placeGroups,
} from "@/core/actions/action-groups";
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
	/** The place the page published, and the one around it (a thread inside a channel); none on a page without one. */
	readonly place?: { readonly place: ActionPlace | null; readonly parent: ActionPlace | null };
}

/** Places shown without a search, and at most for one. */
const maxPlacesIdle = 8;
const maxPlacesFound = 12;

interface Scored {
	readonly item: CommandCentreItemViewModel;
	readonly score: number;
}

/** Search: the root's first row on its own (#687); while typing, a row of its own at the end of the list. */
const searchActionId = "search.open";

const actionId = (action: ActionDefinition) => `action:${action.id}`;

/** What a tie between two matches gives to an action about the place: less than one matching letter. */
const placeBoost = 0.5;

/** The places the root starts with: the one you're in, then the one around it. */
function placeSections(input: CommandCentreInput["place"]): ActionPlace[] {
	return [input?.place ?? null, input?.parent ?? null].filter(
		(place): place is ActionPlace => place !== null,
	);
}

/**
 * What the command centre lists. Without a search: search on its own (`search:` pushes the search view, #687), the
 * section of the place you're in ("This thread"; then the one around it), the recent items, the other groups in their fixed order, then a few places. With one: a single list of the actions and places that fuzzy-match,
 * best first (each row's hint says its group), then one row that searches threads for the text (a command, not a
 * result: the root never lists search results).
 */
export function toCommandCentreGroups(input: CommandCentreInput): CommandCentreGroupViewModel[] {
	const {
		actions: all,
		sequenceOf,
		places,
		recents,
		query,
		mac,
		commands = [],
		inThread = false,
	} = input;
	const sections = placeSections(input.place);
	// Search is never one of the others: it has its row of its own, first at the root and last while typing.
	const search = all.find((action) => action.id === searchActionId);
	const actions = all.filter((action) => action !== search);
	const aboutPlace = (action: ActionDefinition) =>
		sections.some((place) => placeGroups[place].includes(action.group));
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
			boostOf: (value: T) => number = () => 0,
		): Scored[] =>
			list
				.map((value): Scored | null => {
					const item = toItem(value);
					const byLabel = fuzzyScore(query, item.label);
					const byHint = fuzzyScore(query, hintOf(value));
					const score =
						Math.max(byLabel ?? Number.NEGATIVE_INFINITY, (byHint ?? -1e9) - 3) + boostOf(value);
					return byLabel === null && byHint === null ? null : { item, score };
				})
				.filter((scored): scored is Scored => scored !== null)
				.sort((a, b) => b.score - a.score)
				.slice(0, limit);
		// One list, best match first whatever it is, so enter runs the best match.
		const ranked = [
			...found(
				actions,
				actionItem,
				() => "",
				actions.length,
				(action) => (aboutPlace(action) ? placeBoost : 0),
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
	const inPlaces = sections.flatMap((place) =>
		group(
			`place:${place}`,
			translate(actionPlaceLabel(place)),
			take(actions.filter((action) => placeGroups[place].includes(action.group)).map(actionId)),
		),
	);
	const recent = take(recents);
	const byGroup = actionGroups.flatMap((name: ActionGroup) =>
		group(name, translate(actionGroupLabel(name)), [
			...take(actions.filter((action) => action.group === name).map(actionId)),
			...(name === "extensions" ? take(commands.map((command) => commandItem(command).id)) : []),
		]),
	);
	const somePlaces = take(places.map((place) => place.id)).slice(0, maxPlacesIdle);
	return [
		...group("search", "", search ? [{ ...actionItem(search), id: "search:" }] : []),
		...inPlaces,
		...group("recent", translate("commandCentre.group.recent"), recent),
		...byGroup,
		...group("places", translate("commandCentre.group.places"), somePlaces),
	];
}
