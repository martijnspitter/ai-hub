import { HubApiProblem } from "@/core/adapters/hub-api.adapter";
import type { Artifact } from "../types/design.types";
import { designHtml, designSamples } from "./design-samples";
import type { IDesignsAdapter } from "./designs.adapter";

/** A sample design's HTML as a `data:` URL: what the dev server and the workshop's specimens load, with no request. */
export function designSampleUrl(id: string): string {
	return `data:text/html;charset=utf-8,${encodeURIComponent(designHtml(id) ?? "")}`;
}

/** Where the hub serves an artifact's content (`get_artifact_content`). */
function hubContentUrl(id: string): string {
	return `/v1/artifacts/${encodeURIComponent(id)}/content`;
}

/**
 * The stand-in until the hub's API is wired (#786): the sample designs, kept in this browser tab. In the dev server a
 * design's HTML is a `data:` URL (still sandboxed in its frame); in the e2e build it is the hub's content URL, which the
 * spec answers with the ADR's headers (`dev`: whether to use a `data:` URL).
 */
export function createInMemoryDesignsAdapter(dev: boolean = import.meta.env.DEV): IDesignsAdapter {
	return {
		async get(id): Promise<Artifact> {
			const found = designSamples.find((sample) => sample.id === id);
			if (!found) {
				throw new HubApiProblem({
					type: "about:blank",
					title: "Not found",
					status: 404,
					code: "artifact_not_found",
					hint: "Open the design from the message that carries it.",
				});
			}
			return { ...found, contentUrl: dev ? designSampleUrl(id) : hubContentUrl(id) };
		},
	};
}
