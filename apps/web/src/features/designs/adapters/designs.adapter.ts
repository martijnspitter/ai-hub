import { createToken } from "@/core/di/container";
import type { Artifact } from "../types/design.types";

/**
 * What the designs feature asks of the hub (ADR-0039): an artifact's metadata (`get_artifact`), with the URL its content is
 * served from (`get_artifact_content`, `GET /v1/artifacts/{artifact_id}/content`, with the sandbox's CSP). Until the wiring
 * brief lands, `createInMemoryDesignsAdapter` stands in; the commands, slice, use cases and views above it are what they
 * will be.
 */
export interface IDesignsAdapter {
	/** An artifact with its version chain (`get_artifact`); its `contentUrl` is only ever the `src` of a sandboxed frame. */
	get(id: string): Promise<Artifact>;
}

export const DesignsAdapterToken = createToken<IDesignsAdapter>("DesignsAdapter");
