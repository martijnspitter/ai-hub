import { useEffect } from "react";
import { contextOf } from "@/core/actions/action";
import { usePlace } from "@/core/actions/use-place";
import { useInjected } from "@/core/di/use-injected";
import { ActionServiceToken } from "@/core/services/action.service";
import { type DiffLinkContext, diffFullWidthHref } from "../services/diff-links.mapper";
import { toDiffActionData } from "../services/diff-navigation.mapper";
import { partitionFiles } from "../services/diff-view.mapper";
import type {
	DiffInput,
	DiffRecord,
	DiffViewHandlers,
	DiffViewModel,
	DiffViewState,
} from "../types/diff.types";

/**
 * The keys of a diff on screen (#443): tells the action system the diff is there (the context `diff` with the links
 * its keys lead to; on the page also the place "This diff"), gives the controls the actions they run, and, on a phone,
 * leaves the panel for the full page (a sheet is too small for code, and split and the tree need the width).
 */
export function useDiffKeys(args: {
	scope: string;
	input: DiffInput;
	links: DiffLinkContext;
	record: DiffRecord | undefined;
	view: DiffViewState;
	viewModel: DiffViewModel;
	narrow: boolean;
}): DiffViewHandlers {
	const { scope, input, links, record, view, viewModel, narrow } = args;
	const actions = useInjected(ActionServiceToken);
	usePlace(input.surface === "page" ? "diff" : null, { diffId: input.diffId });

	const data =
		record && viewModel.state === "ready"
			? toDiffActionData({
					diffId: input.diffId,
					viewModel,
					partition: partitionFiles(record.document, view),
					viewed: view.viewed,
					links,
					search: input.search,
				})
			: null;
	const dataKey = JSON.stringify(data);
	// biome-ignore lint/correctness/useExhaustiveDependencies: `dataKey` stands for `data`
	useEffect(() => {
		void actions.publish(scope, data ? ["diff"] : [], data ?? {});
	}, [actions, scope, dataKey]);

	const leave = input.surface === "panel" && narrow;
	const fullPath = diffFullWidthHref(links, input.search.file ? { file: input.search.file } : {});
	useEffect(() => {
		if (leave) {
			void actions.runById("nav.open", contextOf({ path: fullPath, replace: "true" }));
		}
	}, [actions, leave, fullPath]);

	return {
		onToggleMode: () => void actions.runById("diff.toggleMode", contextOf(data ?? {})),
		onToggleViewed: (path) =>
			void actions.runById(
				"diff.markViewed",
				contextOf({ diffId: input.diffId, viewedPath: path }),
			),
		onShowAnyway: (path) =>
			void actions.runById(
				"diff.expandCollapsed",
				contextOf({ diffId: input.diffId, showPath: path }),
			),
	};
}
