// What the UI remembers about this browser: the spaces you starred and the sections and thread panel groups you folded
// (#232, docs/design/05).
// Local to the browser for now (a decision of #231); it can move to the server later without a view noticing.
import { createToken } from "../di/container";
import type { UiPrefs } from "../types/ui-prefs.types";
import type { IStorageAdapter } from "./storage.adapter";

export interface IUiPrefsAdapter {
	read(): UiPrefs;
	/** Stars the space, or takes the star off; returns what is stored now. */
	toggleStar(spaceId: string): UiPrefs;
	/** Folds the section, or opens it again; returns what is stored now. */
	toggleSection(section: string): UiPrefs;
	/** Folds all the sections, or opens them all when they are all folded already; returns what is stored now. */
	toggleSections(sections: readonly string[]): UiPrefs;
	/** Shows a channel's threads under it in the sidebar, or hides them; returns what is stored now. */
	setUnfolded(spaceId: string, unfolded: boolean): UiPrefs;
}

export const UiPrefsAdapterToken = createToken<IUiPrefsAdapter>("UiPrefsAdapter");

const key = "ui-prefs";
/** The key the store had when it was the sidebar's alone: read once, so nobody loses their stars and folds. */
const legacyKey = "sidebar";

function strings(value: unknown): string[] {
	return Array.isArray(value)
		? value.filter((item): item is string => typeof item === "string")
		: [];
}

function parseUiPrefs(raw: string | null): UiPrefs {
	try {
		const parsed: unknown = raw === null ? null : JSON.parse(raw);
		if (typeof parsed === "object" && parsed !== null) {
			const { starred, folded, unfolded } = parsed as Record<string, unknown>;
			return { starred: strings(starred), folded: strings(folded), unfolded: strings(unfolded) };
		}
	} catch {
		// Anything unreadable is the same as nothing stored.
	}
	return { starred: [], folded: [], unfolded: [] };
}

const toggled = (list: readonly string[], id: string): string[] =>
	list.includes(id) ? list.filter((item) => item !== id) : [...list, id];

export function createUiPrefsAdapter(storage: IStorageAdapter): IUiPrefsAdapter {
	const read = () => {
		const raw = storage.get(key);
		if (raw !== null) return parseUiPrefs(raw);
		const legacy = storage.get(legacyKey);
		if (legacy === null) return parseUiPrefs(null);
		const prefs = parseUiPrefs(legacy);
		storage.set(key, JSON.stringify(prefs));
		storage.remove(legacyKey);
		return prefs;
	};
	const write = (prefs: UiPrefs) => {
		storage.set(key, JSON.stringify(prefs));
		return prefs;
	};
	return {
		read,
		toggleStar: (spaceId) => {
			const prefs = read();
			return write({ ...prefs, starred: toggled(prefs.starred, spaceId) });
		},
		toggleSection: (section) => {
			const prefs = read();
			return write({ ...prefs, folded: toggled(prefs.folded, section) });
		},
		toggleSections: (sections) => {
			const prefs = read();
			const allFolded = sections.every((section) => prefs.folded.includes(section));
			const others = prefs.folded.filter((section) => !sections.includes(section));
			return write({ ...prefs, folded: allFolded ? others : [...others, ...sections] });
		},
		setUnfolded: (spaceId, unfolded) => {
			const prefs = read();
			const others = prefs.unfolded.filter((id) => id !== spaceId);
			return write({ ...prefs, unfolded: unfolded ? [...others, spaceId] : others });
		},
	};
}
