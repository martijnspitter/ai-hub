import { defineReadCommand } from "@/core/commands/read-command";
import type { IDiffsAdapter } from "../adapters/diffs.adapter";
import { diffLoaded } from "../store/diffs.slice";

/** operationId `get_artifact_content`: a diff artifact's content, the document its view draws. */
export const GetArtifactContentCommand = defineReadCommand({
	type: "get_artifact_content",
	read: (adapter: IDiffsAdapter, payload: { readonly id: string }) =>
		adapter.getContent(payload.id),
	store: (document, payload) => diffLoaded({ id: payload.id, document }),
});
