// The side panel is a search parameter, never a route (docs/design/05 §3): `?panel=thread`, `?panel=agent:$agentId`. It
// opens on any page and survives a reload. Unknown values are ignored.

export type Panel =
	| { readonly kind: "thread" }
	| { readonly kind: "agent"; readonly agentId: string };

/** What a panel is called in the URL. */
export const panelValue = {
	thread: "thread",
	agent: (agentId: string) => `agent:${agentId}`,
} as const;

/** The panel a `?panel=` value names, or null for none or an unknown one. */
export function parsePanel(value: unknown): Panel | null {
	if (typeof value !== "string") {
		return null;
	}
	if (value === "thread") {
		return { kind: "thread" };
	}
	if (value.startsWith("agent:") && value.length > "agent:".length) {
		return { kind: "agent", agentId: value.slice("agent:".length) };
	}
	return null;
}

/** `?panel=` as the route keeps it: only a value that names a panel (absent stays absent). */
export function panelSearch(value: unknown): { panel?: string } {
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
