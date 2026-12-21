import { type HubApiClient, unwrap } from "@/core/adapters/hub-api.adapter";
import { createToken } from "@/core/di/container";
import type { components } from "@/shared/api/schema.gen";
import type { Artifact } from "../types/design.types";

/**
 * What the designs feature asks of the hub (ADR-0039): an artifact's metadata with its version chain (`get_artifact`),
 * and, from the metadata alone, the URL its content is served from (`get_artifact_content`,
 * `GET /v1/artifacts/{artifact_id}/content`, with the sandbox's CSP).
 */
export interface IDesignsAdapter {
	/**
	 * An artifact with its version chain (`get_artifact`): the artifact asked for first, then every member of the chain
	 * (itself included, so each version's commit is known, #849). Its `contentUrl` is only ever the `src` of a sandboxed frame.
	 */
	get(id: string): Promise<readonly Artifact[]>;
}

export const DesignsAdapterToken = createToken<IDesignsAdapter>("DesignsAdapter");

type ApiArtifact = components["schemas"]["Artifact"];

/** Where the hub serves an artifact's content: the one place this URL is built. */
export function contentUrlOf(id: string): string {
	return `/v1/artifacts/${encodeURIComponent(id)}/content`;
}

/** The API's artifact as the app keeps it, with the chain it belongs to (ids, oldest first). */
export function toArtifact(artifact: ApiArtifact, versions: readonly string[]): Artifact {
	return {
		id: artifact.id,
		kind: artifact.kind,
		threadId: artifact.thread_id,
		author: { id: artifact.author.id, displayName: artifact.author.display_name },
		name: artifact.name,
		rationale: artifact.rationale ?? null,
		mediaType: artifact.media_type,
		size: artifact.size,
		sha256: artifact.sha256,
		supersedes: artifact.supersedes ?? null,
		revision: artifact.revision ?? null,
		compare: artifact.compare ?? null,
		versions,
		// `withdrawn` is the fact; the time is there when the hub said it.
		withdrawnAt: artifact.withdrawn ? (artifact.withdrawn_at ?? artifact.created_at) : null,
		createdAt: artifact.created_at,
		contentUrl: contentUrlOf(artifact.id),
	};
}

export function createDesignsAdapter(client: HubApiClient): IDesignsAdapter {
	return {
		async get(id) {
			const detail = await unwrap(
				client.GET("/artifacts/{artifact_id}", { params: { path: { artifact_id: id } } }),
			);
			const chain = detail.versions.map((version) => version.id);
			return [
				toArtifact(detail.artifact, chain),
				...detail.versions
					.filter((version) => version.id !== detail.artifact.id)
					.map((version) => toArtifact(version, chain)),
			];
		},
	};
}
