import { defineReadCommand } from "@/core/commands/read-command";
import type { IDesignsAdapter } from "../adapters/designs.adapter";
import { artifactsLoaded } from "../store/designs.slice";

/** operationId `get_artifact`: an artifact's metadata and its version chain (every member's, #849). */
export const GetArtifactCommand = defineReadCommand({
	type: "get_artifact",
	read: (adapter: IDesignsAdapter, payload: { readonly id: string }) => adapter.get(payload.id),
	store: artifactsLoaded,
});
