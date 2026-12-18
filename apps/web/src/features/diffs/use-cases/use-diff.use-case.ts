import { useEffect, useId } from "react";
import { diffSplitPref } from "@/core/commands/ui-prefs.command";
import { useInjected } from "@/core/di/use-injected";
import { useLayoutRepository } from "@/core/repositories/use-layout.repository";
import { useLoadStatusRepository } from "@/core/repositories/use-request-status.repository";
import { useUiPrefsRepository } from "@/core/repositories/use-ui-prefs.repository";
import { ViewScopeServiceToken } from "@/core/services/view-scope.service";
import {
	useDiffFailuresRepository,
	useDiffsRepository,
	useDiffViewRepository,
} from "../repositories/use-diff.repository";
import type { DiffLinkContext } from "../services/diff-links.mapper";
import { toDiffViewModel } from "../services/diff-view.mapper";
import { DiffsServiceToken } from "../services/diffs.service";
import type { DiffInput } from "../types/diff.types";
import { useDiffKeys } from "./use-diff-keys.use-case";

/**
 * A diff on screen, beside its thread or full width (#443): reads it, then draws its header, tree, stream and notes of
 * collapsed files over one view model (the file in `?file=`, the mode unified or split). What the person did to it
 * (viewed marks, files shown anyway) is a slice by diff; the keys are actions published with the links they lead to.
 */
export function useDiff(input: DiffInput) {
	const service = useInjected(DiffsServiceToken);
	const scopes = useInjected(ViewScopeServiceToken);
	const scope = useId();
	const records = useDiffsRepository();
	const failures = useDiffFailuresRepository();
	const view = useDiffViewRepository(input.diffId);
	const { narrow } = useLayoutRepository();
	const prefs = useUiPrefsRepository();
	const load = useLoadStatusRepository(scope, `diff:${input.diffId}`);

	useEffect(() => {
		void scopes.track(scope, `diff:${input.diffId}`, () => service.loadDiff(input.diffId));
	}, [service, scopes, scope, input.diffId]);
	useEffect(() => () => void scopes.end(scope), [scopes, scope]);

	const record = records[input.diffId];
	const links: DiffLinkContext = {
		surface: input.surface,
		threadId: input.threadId,
		threadPath: input.threadPath,
		diffId: input.diffId,
		mode: input.search.mode,
	};
	const viewModel = toDiffViewModel({
		record,
		failed: load === "failed",
		failureCode: failures[input.diffId],
		view,
		links,
		search: input.search,
		preferredMode: prefs.folded.includes(diffSplitPref) ? "split" : "unified",
		narrow,
	});
	const handlers = useDiffKeys({ scope, input, links, record, view, viewModel, narrow });
	return { viewModel, handlers };
}
