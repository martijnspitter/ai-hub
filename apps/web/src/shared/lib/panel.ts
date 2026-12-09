// The side panel is a search parameter, never a route (docs/design/05 §3): `?panel=overview`, `?panel=agent:$agentId`. It
// opens on any page and survives a reload. Unknown values are ignored; the old `?panel=thread` is the Overview (#600).

export type Panel =
	| { readonly kind: "overview" }
	| { readonly kind: "agent"; readonly agentId: string };

/** What the Overview was called in the URL before #600; it still opens the Overview. */
const legacyThread = "thread";

/** What a panel is called in the URL. */
export const panelValue = {
	overview: "overview",
	agent: (agentId: string) => `agent:${agentId}`,
} as const;

/** The panel a `?panel=` value names, or null for none or an unknown one. */
export function parsePanel(value: unknown): Panel | null {
	if (typeof value !== "string") {
		return null;
	}
	if (value === "overview" || value === legacyThread) {
		return { kind: "overview" };
	}
	if (value.startsWith("agent:") && value.length > "agent:".length) {
		return { kind: "agent", agentId: value.slice("agent:".length) };
	}
	return null;
}

/** `?panel=` as the route keeps it: only a value that names a panel (absent stays absent), `thread` as `overview`. */
export function panelSearch(value: unknown): { panel?: string } {
	if (value === legacyThread) {
		return { panel: panelValue.overview };
	}
	return typeof value === "string" && parsePanel(value) !== null ? { panel: value } : {};
}

/** A path with the panel opened (`value`), or without any panel (`null`). Keeps the other search parameters. */
export function withPanel(path: string, value: string | null): string {
	const [base = path, query = ""] = path.split("?", 2);
	const params = new URLSearchParams(query);
	params.delete("panel");
	if (value !== null) {
		params.append("panel", value);
	}
	const text = params.toString();
	return text === "" ? base : `${base}?${text}`;
}
