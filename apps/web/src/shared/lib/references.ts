// Pull requests, issues, comments and commits mentioned in message text (#267). Client side and pure: no integration is
// needed (ADR-0002, ADR-0009). A reference is parsed into parts and its link is built from those parts on an
// allow-listed host, never from the raw text.

/** What a reference points at. A short `acme/web-app#12` is "either": a pull request or an issue, GitHub redirects. */
type ReferenceKind = "pull" | "issue" | "either" | "commit" | "linear";

export interface Reference {
	readonly kind: ReferenceKind;
	/** `acme/web-app`. */
	readonly repo: string;
	/** The pull request or issue number, or the commit's abbreviated sha. */
	readonly id: string;
	/** Set when it points at a comment or review on the item. */
	readonly comment: boolean;
	/** The link, built from the parts above. */
	readonly url: string;
	/** The short form shown as the link text: `acme/web-app#12`, `acme/web-app@1a2b3c4`. */
	readonly label: string;
	/** The same item whatever way it was written (a URL, `acme/web-app#12`), to list it once. */
	readonly key: string;
}

/** A run of message text: plain, or a reference, with the text it was written as. */
export type ReferenceSegment =
	| { readonly kind: "text"; readonly text: string }
	| { readonly kind: "reference"; readonly text: string; readonly reference: Reference };

export interface ReferenceOptions {
	/**
	 * The Linear issues the thread's hub knows, by `linearItemKey`, with the issue's page (ADR-0037, #643). A key in the text
	 * (`ENG-1234`) is a reference only when it is one of these: with no connection it stays text.
	 */
	readonly linear?: ReadonlyMap<string, string> | undefined;
	/** The thread's repo as `github.com/acme/web-app` (ADR-0013) or `acme/web-app`: what a bare `#12` means. */
	readonly repo?: string | null | undefined;
}

const host = "https://github.com";
/** The shortest sha that names a commit, and how many characters of it a label shows. */
const minShaLength = 7;
const owner = "[A-Za-z0-9](?:[A-Za-z0-9-]*[A-Za-z0-9])?";
const repoName = "[A-Za-z0-9._-]+";
const number = "[1-9][0-9]{0,8}";
const anchor = "#(?:issuecomment-|discussion_r|pullrequestreview-)[0-9]+";

// A Linear issue key: the team's key and the issue's number. Only the ones a thread knows become links (`options.linear`).
const linearKeyPattern = "[A-Z][A-Z0-9]{1,9}-[1-9][0-9]{0,8}";

// Groups: 1 owner, 2 repo, 3 pull|issues, 4 number, 5 anchor | 6 owner, 7 repo, 8 sha (a commit: `/commit/<sha>` or
// `/pull/<n>/commits/<sha>`, as `references.Commits` in Go reads it) | 9 owner, 10 repo, 11 number | 12 number | 13 Linear key.
// A commit's page may continue (`/checks`, `#diff-…`), a pull request's or issue's may not; the commit's sha is 7 to 40 hex
// digits, so a longer hash or a word that goes on is no sha.
const reference = new RegExp(
	[
		`(?<![\\w@/.-])https?://(?:www\\.)?github\\.com/(${owner})/(${repoName})/(?:(pull|issues)/(${number})(${anchor})?)(?![\\w/-])`,
		`(?<![\\w@/.-])https?://(?:www\\.)?github\\.com/(${owner})/(${repoName})/(?:pull/${number}/commits|commit)/([0-9a-f]{7,40})(?![\\w-])`,
		`(?<![\\w@/.:-])(${owner})/(${repoName})#(${number})(?![\\w-])`,
		`(?<![\\w&@/.#:-])#(${number})(?![\\w-])`,
		`(?<![\\w@/.#:-])(${linearKeyPattern})(?![\\w-])`,
	].join("|"),
	"gi",
);

/** Words before a number that make `#1` an ordinal ("step #1"), not an issue. */
const ordinalWords = new Set(["step", "number", "no", "nr", "item", "point", "rule", "option"]);

function isOrdinal(before: string): boolean {
	const word = /([A-Za-z]+)\.?\s+$/.exec(before)?.[1];
	return word !== undefined && ordinalWords.has(word.toLowerCase());
}

/** The key of a pull request or issue, as `Reference.key` has it: lets state the hub knows by repo and number find the link. */
export function itemKey(repo: string, id: string | number): string {
	return `${repo.toLowerCase()}#${id}`;
}

/** The key of a commit, as `Reference.key` has it: the repo and the sha as written (7 to 40 hex digits), lower case. */
export function commitKey(repo: string, sha: string): string {
	return `${repo.toLowerCase()}@${sha.toLowerCase()}`;
}

/** Whether two shas (7 to 40 characters) name one commit: one is the start of the other (`references.SameCommit` in Go). */
export function sameCommit(a: string, b: string): boolean {
	const [x, y] = [a.toLowerCase(), b.toLowerCase()];
	return (
		x.length >= minShaLength && y.length >= minShaLength && (x.startsWith(y) || y.startsWith(x))
	);
}

/** The key of a Linear issue (`ENG-1234`, in any case), as `Reference.key` and the thread's known issues have it. */
export function linearItemKey(key: string): string {
	return `linear:${key.toUpperCase()}`;
}

/** The reference a link the markdown plugin made for a Linear issue is (`data-linear` holds its `linearItemKey`). */
export function linearReference(url: string, key: unknown): Reference | null {
	return typeof key === "string" && key.startsWith("linear:")
		? linearIssue(key.slice("linear:".length), url)
		: null;
}

function linearIssue(written: string, url: string): Reference {
	const label = written.toUpperCase();
	const [team = "", id = ""] = label.split("-");
	return { kind: "linear", repo: team, id, comment: false, url, label, key: linearItemKey(label) };
}

function item(
	kind: "pull" | "issue" | "either",
	repo: string,
	id: string,
	comment: boolean,
	anchorPart = "",
): Reference {
	const path = kind === "pull" ? "pull" : "issues"; // "either" too: /issues/12 redirects to a pull request
	return {
		kind,
		repo,
		id,
		comment,
		url: `${host}/${repo}/${path}/${id}${anchorPart}`,
		label: `${repo}#${id}`,
		key: itemKey(repo, id),
	};
}

function commit(repo: string, sha: string): Reference {
	const id = sha.toLowerCase();
	return {
		kind: "commit",
		repo,
		id: id.slice(0, minShaLength),
		comment: false,
		url: `${host}/${repo}/commit/${id}`,
		label: `${repo}@${id.slice(0, minShaLength)}`,
		key: commitKey(repo, id),
	};
}

/** `github.com/acme/web-app` or `acme/web-app` → `acme/web-app`; null for another host or anything else. */
export function githubRepo(repo: string | null | undefined): string | null {
	const match = new RegExp(`^(?:github\\.com/)?(${owner}/${repoName})$`, "i").exec(
		repo?.trim() ?? "",
	);
	return match?.[1] ?? null;
}

/** The reference a URL is, or null for anything else (another host, another page of the repo). */
export function referenceFromUrl(url: string): Reference | null {
	const segments = splitReferences(url);
	const only = segments[0];
	return segments.length === 1 && only?.kind === "reference" && only.text === url
		? only.reference
		: null;
}

/** Splits text into plain runs and references. `#12` is a reference only when `options.repo` says which repo. */
export function splitReferences(text: string, options: ReferenceOptions = {}): ReferenceSegment[] {
	const threadRepo = githubRepo(options.repo);
	const out: ReferenceSegment[] = [];
	let at = 0;
	for (const match of text.matchAll(reference)) {
		const start = match.index ?? 0;
		const written = match[0];
		let found: Reference | null = null;
		if (match[1] !== undefined && match[2] !== undefined && match[4] !== undefined) {
			const kind = match[3]?.toLowerCase() === "pull" ? "pull" : "issue";
			found = item(
				kind,
				`${match[1]}/${match[2]}`,
				match[4],
				match[5] !== undefined,
				match[5]?.toLowerCase(),
			);
		} else if (match[6] !== undefined && match[7] !== undefined && match[8] !== undefined) {
			found = commit(`${match[6]}/${match[7]}`, match[8]);
		} else if (match[9] !== undefined && match[10] !== undefined && match[11] !== undefined) {
			found = item("either", `${match[9]}/${match[10]}`, match[11], false);
		} else if (match[12] !== undefined && threadRepo && !isOrdinal(text.slice(0, start))) {
			found = item("either", threadRepo, match[12], false);
		} else if (match[13] !== undefined) {
			const url = options.linear?.get(linearItemKey(match[13]));
			found = url ? linearIssue(match[13], url) : null;
		}
		if (!found) {
			continue;
		}
		if (start > at) {
			out.push({ kind: "text", text: text.slice(at, start) });
		}
		out.push({ kind: "reference", text: written, reference: found });
		at = start + written.length;
	}
	if (at < text.length) {
		out.push({ kind: "text", text: text.slice(at) });
	}
	return out;
}

/** Message Markdown without its code: fenced blocks and inline code never hold references. */
function withoutCode(markdown: string): string {
	return markdown
		.replace(/^( {0,3})(`{3,}|~{3,})[^\n]*\n[\s\S]*?(?:\n {0,3}\2[`~]*[ \t]*$|$(?![\s\S]))/gm, "\n")
		.replace(/(`+)[^`]*?\1/g, " ");
}

/** The items a message body mentions, once each, in order. Code is skipped. */
export function extractReferences(markdown: string, options: ReferenceOptions = {}): Reference[] {
	const found = new Map<string, Reference>();
	for (const segment of splitReferences(withoutCode(markdown), options)) {
		if (segment.kind === "reference" && !found.has(segment.reference.key)) {
			found.set(segment.reference.key, segment.reference);
		}
	}
	return [...found.values()];
}
