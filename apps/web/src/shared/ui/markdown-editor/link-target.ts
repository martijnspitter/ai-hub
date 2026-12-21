// What a person types into the link bar, made into an address the document may hold (or refused). Only web links and
// mail links: anything else (`javascript:`, `data:`) is no link, the way `sanitizeLinkHref` refuses it again in the engine.

/** `https://x.y`, `x.y/a` (https is assumed), `me@x.io` (mail); null for anything else. */
export function linkTarget(input: string): string | null {
	const text = input.trim();
	if (text === "" || /\s/.test(text)) return null;
	if (/^(?:https?:\/\/|mailto:)\S+$/i.test(text)) return text;
	if (/^[^\s@/:]+@[^\s@/:]+\.[^\s@/:]+$/.test(text)) return `mailto:${text}`;
	if (/^(?:[a-z0-9-]+\.)+[a-z]{2,}(?:[/?#:]\S*)?$/i.test(text)) return `https://${text}`;
	return null;
}
