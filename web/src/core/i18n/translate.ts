// i18n from day one (ADR-0019): every user-facing string goes through translate(key) with a real key. English is the
// only locale for now, so the bundle is static; adding a locale means adding a bundle with the same keys.
import { en } from "./en";

export type TranslationKey = keyof typeof en;
export type TranslationParams = Readonly<Record<string, string | number>>;

const bundle: Readonly<Record<TranslationKey, string>> = en;

/** Returns the text for `key`, replacing `{name}` placeholders. Interpolate, never concatenate translated parts. */
export function translate(key: TranslationKey, params?: TranslationParams): string {
	const text = bundle[key];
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
