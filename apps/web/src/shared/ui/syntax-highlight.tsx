// Code highlighted with the app's one Shiki instance (shared/ui/code-highlighter.ts, loaded lazily), for a caller that
// lays the lines out itself (a diff's rows). Until the colours arrive the same text shows plain in the same boxes, so
// nothing shifts. A small cache keeps what was drawn, so a region that scrolls away and back is coloured at once.
import { type ReactNode, useEffect, useState } from "react";
import { codeLanguage } from "../lib/code-languages";
import { cx } from "../lib/cx";
import type { CodeToken } from "./code-highlighter";

type Tokens = readonly (readonly CodeToken[])[];

const cache = new Map<string, Tokens>();
const cacheSize = 300;

const keyOf = (language: string, code: string) => `${language}\0${code}`;

function remember(key: string, tokens: Tokens) {
	cache.delete(key);
	cache.set(key, tokens);
	if (cache.size > cacheSize) {
		cache.delete(cache.keys().next().value as string);
	}
}

/** Calls `children` with the tokens of each line of `code` once they exist, and with `null` until then (or for a language without a grammar). */
export function SyntaxHighlight({
	code,
	language,
	children,
}: {
	readonly code: string;
	/** The grammar's name as the author gave it; unknown ones show plain. */
	readonly language: string | null;
	readonly children: (tokens: Tokens | null) => ReactNode;
}) {
	const grammar = codeLanguage(language);
	const key = grammar ? keyOf(grammar, code) : "";
	const [held, setHeld] = useState<{ key: string; tokens: Tokens } | null>(null);

	useEffect(() => {
		if (!grammar || cache.has(key)) {
			return;
		}
		let cancelled = false;
		import("./code-highlighter")
			.then(({ highlightCode }) => highlightCode(code, grammar))
			.then(
				(tokens) => {
					remember(key, tokens);
					if (!cancelled) {
						setHeld({ key, tokens });
					}
				},
				// It stays plain text: still readable, just not coloured.
				() => undefined,
			);
		return () => {
			cancelled = true;
		};
	}, [code, grammar, key]);

	const tokens = grammar ? (cache.get(key) ?? (held?.key === key ? held.tokens : null)) : null;
	return <>{children(tokens)}</>;
}

/** One line of code: its tokens coloured, or the plain text while there are none. */
export function TokenText({
	tokens,
	text,
}: {
	readonly tokens: readonly CodeToken[] | undefined;
	readonly text: string;
}) {
	if (!tokens) {
		return text;
	}
	return tokens.map((token, index) => (
		<span
			// Tokens of a line never reorder: their position is their identity.
			// biome-ignore lint/suspicious/noArrayIndexKey: see above
			key={index}
			style={{ color: token.color }}
			className={cx(token.italic && "italic", token.bold && "font-semibold")}
		>
			{token.content}
		</span>
	));
}
