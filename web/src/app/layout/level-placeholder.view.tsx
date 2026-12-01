import { type TranslationKey, translate } from "@/core/i18n/translate";

/** A level that has a place in the shell but no feature yet. */
export function LevelPlaceholderView({
	titleKey,
	descriptionKey,
}: {
	titleKey: TranslationKey;
	descriptionKey: TranslationKey;
}) {
	return (
		<div className="flex max-w-xl flex-col gap-2">
			<h1 className="font-semibold text-2xl">{translate(titleKey)}</h1>
			<p className="text-ink-muted">{translate(descriptionKey)}</p>
		</div>
	);
}
