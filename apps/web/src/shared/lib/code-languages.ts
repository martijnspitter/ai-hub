// Which fenced languages get syntax highlighting (#161), and how a diff's lines read. Pure: the grammars themselves load
// lazily in ui/code-highlighter.ts.

/** The Shiki grammars we highlight; any other language shows as plain text with its label. */
const codeLanguages = [
	"c",
	"cpp",
	"csharp",
	"css",
	"diff",
	"dockerfile",
	"go",
	"graphql",
	"html",
	"java",
	"javascript",
	"json",
	"jsx",
	"kotlin",
	"makefile",
	"markdown",
	"php",
	"python",
	"ruby",
	"rust",
	"shellscript",
	"sql",
	"swift",
	"toml",
	"tsx",
	"typescript",
	"xml",
	"yaml",
] as const;

export type CodeLanguage = (typeof codeLanguages)[number];

/** Fence names people write, beyond the grammar ids themselves. */
const aliases: Readonly<Record<string, CodeLanguage>> = {
	"c++": "cpp",
	bash: "shellscript",
	cs: "csharp",
	gql: "graphql",
	js: "javascript",
	jsonc: "json",
	kt: "kotlin",
	make: "makefile",
	md: "markdown",
	patch: "diff",
	py: "python",
	rb: "ruby",
	rs: "rust",
	sh: "shellscript",
	shell: "shellscript",
	ts: "typescript",
	yml: "yaml",
	zsh: "shellscript",
};

const known = new Set<string>(codeLanguages);

/** The language a fence names (`language-go` → `go`), as written; null for an unlabelled fence. */
export function fenceLanguage(
	className: string | ReadonlyArray<string | number> | undefined,
): string | null {
	const classes = typeof className === "string" ? className.split(/\s+/) : (className ?? []);
	for (const name of classes) {
		if (String(name).startsWith("language-")) {
			return String(name).slice("language-".length);
		}
	}
	return null;
}

/** The grammar for a fence's language, or null when we don't highlight it. */
export function codeLanguage(fence: string | null): CodeLanguage | null {
	if (fence === null) {
		return null;
	}
	const name = fence.toLowerCase();
	return aliases[name] ?? (known.has(name) ? (name as CodeLanguage) : null);
}

/** Files with no extension that a grammar knows by their name. */
const named: Readonly<Record<string, CodeLanguage>> = {
	dockerfile: "dockerfile",
	makefile: "makefile",
};

/** The grammar for a file by its path (`src/a.ts` → `typescript`, `Makefile` → `makefile`), or null when we don't highlight it. */
export function languageOfPath(path: string): CodeLanguage | null {
	const name = path.slice(path.lastIndexOf("/") + 1).toLowerCase();
	const dot = name.lastIndexOf(".");
	return dot > 0 ? codeLanguage(name.slice(dot + 1)) : (named[name] ?? null);
}

/** A diff line that adds or removes something (not the `+++`/`---` file headers); null for the rest. */
export function diffLineKind(line: string): "added" | "removed" | null {
	if (line.startsWith("+") && !line.startsWith("+++")) {
		return "added";
	}
	if (line.startsWith("-") && !line.startsWith("---")) {
		return "removed";
	}
	return null;
}
