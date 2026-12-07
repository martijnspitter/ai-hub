// i18n from day one (ADR-0019): every user-facing string goes through translate(key) with a real key. English is the
// only locale for now; adding a locale means adding a bundle with the same keys.
//
// Core can't import features, so it doesn't own the bundle: `app/i18n.ts` merges core's and every feature's keys,
// registers the result here and declares `TranslationCatalog`, which makes `TranslationKey` the union of all of them.
// The app entry and the Vitest setup import it first.

/**
 * Filled in by `app/i18n.ts` (declaration merging) with the merged English bundle. `@public`: knip sees no importer.
 * @public
 */
// biome-ignore lint/suspicious/noEmptyInterface: augmented by app/i18n.ts.
export interface TranslationCatalog {}

export type TranslationKey = keyof TranslationCatalog;
export type TranslationParams = Readonly<Record<string, string | number>>;

let bundle: Readonly<Record<string, string>> = {};

/** Merges bundles into one, throwing on a key two of them define. */
export function mergeTranslations<const T extends readonly Record<string, string>[]>(
	...parts: T
): UnionToIntersection<T[number]> {
	const merged: Record<string, string> = {};
	for (const part of parts) {
		for (const [key, text] of Object.entries(part)) {
			if (Object.hasOwn(merged, key)) {
				throw new Error(`translation key defined twice: ${key}`);
			}
			merged[key] = text;
		}
	}
	return merged as UnionToIntersection<T[number]>;
}

type UnionToIntersection<U> = (U extends unknown ? (arg: U) => void : never) extends (
	arg: infer I,
) => void
	? I
	: never;

export function registerTranslations(next: Readonly<Record<string, string>>): void {
	bundle = next;
}

/** Returns the text for `key`, replacing `{name}` placeholders. Interpolate, never concatenate translated parts. */
export function translate(key: TranslationKey, params?: TranslationParams): string {
	const text = bundle[key];
	if (text === undefined) {
		throw new Error(`translations not registered, or unknown key: ${key}`);
	}
	if (!params) {
		return text;
	}
	return text.replace(/\{(\w+)\}/g, (placeholder, name: string) =>
		name in params ? String(params[name]) : placeholder,
	);
}

/** For keys built at runtime, such as `problem.<code>` from an API problem. */
export function isTranslationKey(key: string): key is TranslationKey {
	return Object.hasOwn(bundle, key);
}
