// What the UI remembers about this browser: the sections and thread panel groups you folded and the channels whose threads
// are unfolded (#232, docs/design/05). Stars used to be here: they live on the hub now (#654), and `takeStars` hands
// what an older version of the app kept to the one-time move (#663).
import { createToken } from "../di/container";
import type { UiPrefs } from "../types/ui-prefs.types";
import type { IStorageAdapter } from "./storage.adapter";

export interface IUiPrefsAdapter {
	read(): UiPrefs;
	/** The stars an older version kept in this browser (space ids, or channel names), dropped from storage: once. */
	takeStars(): readonly string[];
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

function parsed(raw: string | null): Record<string, unknown> {
	try {
		const value: unknown = raw === null ? null : JSON.parse(raw);
		if (typeof value === "object" && value !== null) return value as Record<string, unknown>;
	} catch {
		// Anything unreadable is the same as nothing stored.
	}
	return {};
}

function parseUiPrefs(raw: string | null): UiPrefs {
	const { folded, unfolded } = parsed(raw);
	return { folded: strings(folded), unfolded: strings(unfolded) };
}

const legacyStars = (raw: string | null) => strings(parsed(raw).starred);

const toggled = (list: readonly string[], id: string): string[] =>
	list.includes(id) ? list.filter((item) => item !== id) : [...list, id];

export function createUiPrefsAdapter(storage: IStorageAdapter): IUiPrefsAdapter {
	const read = () => {
		const raw = storage.get(key);
		if (raw !== null) return parseUiPrefs(raw);
		const legacy = storage.get(legacyKey);
		if (legacy === null) return parseUiPrefs(null);
		storage.set(key, legacy);
		storage.remove(legacyKey);
		return parseUiPrefs(legacy);
	};
	// Stars not taken yet stay in storage, so a fold before the move loses none.
	const write = (prefs: UiPrefs) => {
		const starred = legacyStars(storage.get(key));
		storage.set(key, JSON.stringify(starred.length > 0 ? { ...prefs, starred } : prefs));
		return prefs;
	};
	return {
		read,
		takeStars: () => {
			read();
			const starred = legacyStars(storage.get(key));
			if (starred.length > 0) storage.set(key, JSON.stringify(read()));
			return starred;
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
