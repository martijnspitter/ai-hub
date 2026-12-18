import { defineReadCommand } from "@/core/commands/read-command";
import type { IDiffsAdapter } from "../adapters/diffs.adapter";
import { diffLoaded } from "../store/diffs.slice";

/**
 * Reads a diff: its artifact's metadata and version chain, and its content. The stand-in's own type; wiring splits it
 * into the hub's `get_artifact` and `get_artifact_content` (ADR-0039) or keeps one command over both calls.
 */
export const GetDiffCommand = defineReadCommand({
	type: "get_diff",
	read: (adapter: IDiffsAdapter, payload: { readonly id: string }) => adapter.get(payload.id),
	store: diffLoaded,
});
