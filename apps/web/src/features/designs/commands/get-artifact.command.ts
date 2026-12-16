import { defineReadCommand } from "@/core/commands/read-command";
import type { IDesignsAdapter } from "../adapters/designs.adapter";
import { artifactLoaded } from "../store/designs.slice";

/** operationId `get_artifact`: an artifact's metadata and its version chain. */
export const GetArtifactCommand = defineReadCommand({
	type: "get_artifact",
	read: (adapter: IDesignsAdapter, payload: { readonly id: string }) => adapter.get(payload.id),
	store: artifactLoaded,
});
