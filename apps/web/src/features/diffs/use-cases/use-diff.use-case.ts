import { useEffect, useId, useMemo } from "react";
import { diffSplitPref } from "@/core/commands/ui-prefs.command";
import { useInjected } from "@/core/di/use-injected";
import { useLayoutRepository } from "@/core/repositories/use-layout.repository";
import { useLoadStatusRepository } from "@/core/repositories/use-request-status.repository";
import { useUiPrefsRepository } from "@/core/repositories/use-ui-prefs.repository";
import { ViewScopeServiceToken } from "@/core/services/view-scope.service";
import { toVersionLinks, useDiffComments } from "@/features/anchored-comments";
import { useArtifactsRepository } from "@/features/designs";
import { useDiffComparison } from "@/features/diff-comparisons";
import {
	useDiffDocumentsRepository,
	useDiffFailuresRepository,
	useDiffViewRepository,
} from "../repositories/use-diff.repository";
import { type DiffLinkContext, diffHref } from "../services/diff-links.mapper";
import { toDiffRecord } from "../services/diff-record.mapper";
import { toDiffViewModel } from "../services/diff-view.mapper";
import { DiffsServiceToken } from "../services/diffs.service";
import type { DiffInput } from "../types/diff.types";
import { useDiffKeys } from "./use-diff-keys.use-case";

/**
 * A diff on screen, beside its thread or full width (#443): reads it (its artifact, whose chain of versions the event
 * stream keeps current, and its content), then draws its header, tree, stream and notes of
 * collapsed files over one view model (the file in `?file=`, the mode unified or split). What the person did to it
 * (viewed marks) is a slice by diff; the keys are actions published with the links they lead to. The comments on its
 * lines and the box for a new one are the anchored-comments feature's (#444), drawn under the lines. Comparing with an
 * earlier version is the diff-comparisons feature's (#849).
 */
export function useDiff(input: DiffInput) {
	const service = useInjected(DiffsServiceToken);
	const scopes = useInjected(ViewScopeServiceToken);
	const scope = useId();
	const artifacts = useArtifactsRepository();
	const documents = useDiffDocumentsRepository();
	const failures = useDiffFailuresRepository();
	const view = useDiffViewRepository(input.diffId);
	const { narrow } = useLayoutRepository();
	const prefs = useUiPrefsRepository();
	const load = useLoadStatusRepository(scope, `diff:${input.diffId}`);

	useEffect(() => {
		void scopes.track(scope, `diff:${input.diffId}`, () =>
			service.loadDiff(input.diffId, input.threadId),
		);
	}, [service, scopes, scope, input.diffId, input.threadId]);
	useEffect(() => () => void scopes.end(scope), [scopes, scope]);

	const artifact = artifacts[input.diffId];
	const document = documents[input.diffId];
	const record = useMemo(() => toDiffRecord(artifact, document), [artifact, document]);
	const links: DiffLinkContext = {
		surface: input.surface,
		threadId: input.threadId,
		threadPath: input.threadPath,
		diffId: input.diffId,
		mode: input.search.mode,
	};
	const comments = useDiffComments({
		scope,
		diffId: input.diffId,
		threadId: input.threadId,
		document,
		links: toVersionLinks(record?.versions ?? [input.diffId], (id, file, line) =>
			diffHref(links, { file, ...(line ? { line } : {}) }, id),
		),
	});
	// Comparing with an earlier version (#849): a comparison is a diff of its own, whose lines take no comments.
	const comparison = useDiffComparison({
		diffId: input.diffId,
		threadId: input.threadId,
		threadPath: input.threadPath,
		surface: input.surface,
		mode: input.search.mode,
		hrefOf: (id) => diffHref(links, {}, id),
	});
	const viewModel = toDiffViewModel({
		record,
		failed: load === "failed",
		failureCode: failures[input.diffId],
		view,
		links,
		search: input.search,
		selection: comments.selection,
		comments: comments.viewModel,
		comparison: comparison.viewModel,
		preferredMode: prefs.folded.includes(diffSplitPref) ? "split" : "unified",
		narrow,
	});
	const handlers = useDiffKeys({ scope, input, links, record, view, viewModel, narrow });
	return {
		viewModel,
		handlers: { ...handlers, ...comments.handlers, ...comparison.handlers },
	};
}
