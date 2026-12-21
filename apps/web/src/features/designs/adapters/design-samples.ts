// Sample designs (#786), for the workshop's specimens and the e2e specs: small self-contained pages, as an agent would post them (inline CSS and script, no
// network), in `samples/*.html` (the e2e specs read the same files to serve them from their mock of the content
// endpoint). `hostile` and `runaway` are what ADR-0039 decision 4 is tested with: everything a malicious design would try.

import type { Artifact } from "../types/design.types";
import compact1 from "./samples/compact-1.html?raw";
import compact2 from "./samples/compact-2.html?raw";
import hostile from "./samples/hostile.html?raw";
import roomy from "./samples/roomy.html?raw";
import runaway from "./samples/runaway.html?raw";
import tabs from "./samples/tabs.html?raw";

const author = { id: "agt_anna", displayName: "Anna's agent" };
const threadId = "msg_root";

function sample(
	id: string,
	name: string,
	rationale: string | null,
	extra: Partial<DesignSample> = {},
): DesignSample {
	return {
		id,
		kind: "design",
		threadId,
		author,
		name,
		rationale,
		mediaType: "text/html",
		size: 1024,
		sha256: `sha-${id}`,
		supersedes: null,
		revision: null,
		compare: null,
		versions: [id],
		withdrawnAt: null,
		createdAt: "2026-12-16T09:41:00Z",
		...extra,
	};
}

const compactVersions = ["art_sample_compact_1", "art_sample_compact_2"];

/** A sample's metadata: everything but where its HTML is served from, which is the adapter's to say. */
export type DesignSample = Omit<Artifact, "contentUrl">;

export const designSamples: readonly DesignSample[] = [
	sample("art_sample_roomy", "A · Roomy", "Big rows, one action each: easy to hit on a phone."),
	sample("art_sample_compact_1", "B · Compact", "Dense rows: twice as many uploads on screen.", {
		versions: compactVersions,
	}),
	sample("art_sample_compact_2", "B · Compact", "Same, with a filter for failed uploads.", {
		versions: compactVersions,
		supersedes: "art_sample_compact_1",
		createdAt: "2026-12-16T10:05:00Z",
	}),
	sample("art_sample_tabs", "C · Tabs", "Active and finished uploads in two tabs."),
	sample("art_sample_withdrawn", "D · Withdrawn", "Withdrawn by its author.", {
		withdrawnAt: "2026-12-16T11:00:00Z",
	}),
	sample("art_sample_hostile", "Hostile", "Tries to reach the app, the network and the top page."),
	sample("art_sample_runaway", "Runaway", "Navigates itself to another page as soon as it loads."),
];

const html: Readonly<Record<string, string>> = {
	art_sample_roomy: roomy,
	art_sample_compact_1: compact1,
	art_sample_compact_2: compact2,
	art_sample_tabs: tabs,
	art_sample_withdrawn: roomy,
	art_sample_hostile: hostile,
	art_sample_runaway: runaway,
};

/** A sample design's HTML; null for an id the samples don't have. */
function designHtml(id: string): string | null {
	return html[id] ?? null;
}

/** A sample design's HTML as a `data:` URL: what the workshop's specimens load (still sandboxed in their frame), with no request. */
export function designSampleUrl(id: string): string {
	return `data:text/html;charset=utf-8,${encodeURIComponent(designHtml(id) ?? "")}`;
}
