import type { ActionDefinition } from "@/core/actions/action";
import { translate } from "@/core/i18n/translate";
import type { SearchPreview } from "@/features/search";
import { fuzzyScore } from "@/shared/lib/fuzzy";
import { paths } from "@/shared/lib/paths";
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
	/** Item ids the person ran lately, latest first. */
	readonly recents: readonly string[];
	readonly query: string;
	readonly mac: boolean;
	/** What the hub finds in messages for the query (the group after the local ones); none while nothing is typed. */
	readonly messages?: {
		readonly state: "loading" | "ready" | "failed";
		readonly hits: readonly SearchPreview[];
	};
}

/** Places shown without a search, and at most for one. */
export const maxPlacesIdle = 8;
export const maxPlacesFound = 12;

interface Scored {
	readonly item: CommandCentreItemViewModel;
	readonly score: number;
}

const actionId = (action: ActionDefinition) => `action:${action.id}`;

/**
 * What the command centre lists. Without a search: what the current view suggests (its own actions), the recent
 * items, then the global actions and a few places. With one: the actions and places that fuzzy-match, best first.
 */
export function toCommandCentreGroups(input: CommandCentreInput): CommandCentreGroupViewModel[] {
	const { actions, sequenceOf, places, recents, query, mac, messages } = input;
	const actionItem = (action: ActionDefinition): CommandCentreItemViewModel => ({
		id: actionId(action),
		label: translate(action.label),
		hint: action.where === "global" ? "" : whereLabel(action.where),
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
	const group = (
		kind: "suggested" | "recent" | "actions" | "places" | "messages",
		items: readonly CommandCentreItemViewModel[],
	): CommandCentreGroupViewModel[] =>
		items.length === 0
			? []
			: [{ value: kind, label: translate(`commandCentre.group.${kind}`), items }];

	if (query.trim() !== "") {
		// Local matches are instant and come first; the hub's answer follows, and "search messages" is always there.
		const messageItems = (): CommandCentreItemViewModel[] => {
			const state = messages?.state ?? "loading";
			const hits = messages?.hits ?? [];
			const searchHint = {
				loading: translate("commandCentre.messages.loading"),
				failed: translate("commandCentre.messages.failed"),
				ready:
					hits.length === 0
						? translate("commandCentre.messages.none")
						: translate("commandCentre.messages.more"),
			}[state];
			return [
				{
					id: `search:${paths.searchFor(query.trim())}`,
					label: translate("commandCentre.messages.search", { query: query.trim() }),
					hint: searchHint,
					keys: [],
				},
				...hits.map((hit) => ({
					id: `result:${hit.path}`,
					label: hit.title,
					hint: hit.hint,
					keys: [],
				})),
			];
		};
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
		// The group with the best match comes first, so enter runs the best match whatever it is.
		return [
			{ kind: "actions" as const, found: found(actions, actionItem, () => "", actions.length) },
			{
				kind: "places" as const,
				found: found(places, placeItem, (place) => place.hint, maxPlacesFound),
			},
		]
			.sort((a, b) => (b.found[0]?.score ?? -Infinity) - (a.found[0]?.score ?? -Infinity))
			.flatMap(({ kind, found: scored }) =>
				group(
					kind,
					scored.map((entry) => entry.item),
				),
			)
			.concat(messages ? group("messages", messageItems()) : []);
	}

	const items = new Map<string, CommandCentreItemViewModel>([
		...actions.map((action) => [actionId(action), actionItem(action)] as const),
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
	const suggested = take(actions.filter((action) => action.where !== "global").map(actionId));
	const recent = take(recents);
	const rest = take(actions.map(actionId));
	const somePlaces = take(places.map((place) => place.id).filter((id) => !used.has(id))).slice(
		0,
		maxPlacesIdle,
	);
	return [
		...group("suggested", suggested),
		...group("recent", recent),
		...group("actions", rest),
		...group("places", somePlaces),
	];
}
