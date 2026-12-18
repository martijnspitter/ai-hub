import { type DiffSearch, panelValue, withDiffSearch, withPanel } from "@/shared/lib/panel";
import { paths } from "@/shared/lib/paths";
import type { DiffSurface } from "../types/diff.types";

/** What the links of a diff need: where it is drawn, the thread and which diff of its chain. */
export interface DiffLinkContext {
	readonly surface: DiffSurface;
	readonly threadId: string;
	/** The thread's own path, where the panel opens; empty when unknown (a page without the panel). */
	readonly threadPath: string;
	readonly diffId: string;
	/** `?mode=` as the URL has it: kept on every link so an explicit choice survives moving about. */
	readonly mode: DiffSearch["mode"] | undefined;
}

/** The place of a diff of the chain (`diffId` itself unless a version is named). */
function place(context: DiffLinkContext, diffId: string): string {
	return context.surface === "panel"
		? withPanel(context.threadPath, panelValue.diff(diffId))
		: paths.diff(context.threadId, diffId);
}

/** A link of the same surface: another file or hunk, or another version, with the explicit mode kept. */
export function diffHref(
	context: DiffLinkContext,
	search: Omit<DiffSearch, "mode"> = {},
	diffId: string = context.diffId,
): string {
	return withDiffSearch(place(context, diffId), {
		...search,
		...(context.mode ? { mode: context.mode } : {}),
	});
}

/** The same place with the other mode chosen explicitly (when `?mode=` is in charge). */
export function diffModeHref(
	context: DiffLinkContext,
	search: Omit<DiffSearch, "mode">,
	mode: NonNullable<DiffSearch["mode"]>,
): string {
	return withDiffSearch(place(context, context.diffId), { ...search, mode });
}

/** The panel's "Full width": the same diff and file on its own page. */
export function diffFullWidthHref(
	context: DiffLinkContext,
	search: Omit<DiffSearch, "mode">,
): string {
	return withDiffSearch(paths.diff(context.threadId, context.diffId), {
		...search,
		...(context.mode ? { mode: context.mode } : {}),
	});
}
