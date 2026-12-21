import { useEffect, useId } from "react";
import { contextOf } from "@/core/actions/action";
import { useInjected } from "@/core/di/use-injected";
import { useLayoutRepository } from "@/core/repositories/use-layout.repository";
import { useRequestStatusRepository } from "@/core/repositories/use-request-status.repository";
import { ActionServiceToken } from "@/core/services/action.service";
import { ViewScopeServiceToken } from "@/core/services/view-scope.service";
import { DesignsServiceToken, useArtifactsRepository } from "@/features/designs";
import { useDiffComparisonRepository } from "../repositories/use-diff-comparison.repository";
import { toDiffComparisonViewModel } from "../services/diff-comparison.mapper";
import { DiffComparisonsServiceToken } from "../services/diff-comparisons.service";
import type { DiffComparisonHandlers } from "../types/diff-comparison.types";

const request = "compare";

/**
 * Comparing the diff on screen with an earlier version (#849): the picker of its earlier versions, what an open
 * comparison says about itself, and the hub's refusals in place. Comparing is the action `diff.compare` (the picker's
 * items, the retry), tracked here so the picker shows it is waiting (the first compare of a pull request reads GitHub);
 * a refusal is kept for the view (`change_diff_comparison`) and success opens the comparison (then-open). A comparison
 * is a diff of its own: the version it is the changes up to is read here, for the version numbers and the picker.
 */
export function useDiffComparison(input: {
	diffId: string;
	threadId: string;
	threadPath: string;
	surface: "panel" | "page";
	mode: "unified" | "split" | undefined;
	/** Where a version of the chain opens, in the same view. */
	hrefOf: (id: string) => string;
}) {
	const { diffId, threadId, threadPath, surface, mode, hrefOf } = input;
	const actions = useInjected(ActionServiceToken);
	const scopes = useInjected(ViewScopeServiceToken);
	const service = useInjected(DiffComparisonsServiceToken);
	const designs = useInjected(DesignsServiceToken);
	const scope = useId();
	const { narrow } = useLayoutRepository();
	const artifacts = useArtifactsRepository();
	const state = useDiffComparisonRepository(diffId);
	const status = useRequestStatusRepository(scope, request);
	const artifact = artifacts[diffId];
	const laterId = artifact?.compare?.to ?? diffId;
	const laterKnown = laterId in artifacts;

	// A comparison names the version it is the changes up to; its chain is what the numbers and the picker are made of.
	useEffect(() => {
		if (artifact?.compare && !laterKnown) {
			void designs.loadArtifact(laterId);
		}
	}, [designs, artifact?.compare, laterKnown, laterId]);
	useEffect(
		() => () => {
			void scopes.end(scope);
			void service.changeComparison(diffId, { kind: "reset" });
		},
		[scopes, service, scope, diffId],
	);

	const viewModel = toDiffComparisonViewModel({
		artifact,
		artifacts,
		state,
		pending: status === "pending",
		narrow,
		hrefOf,
	});
	const canCompare = viewModel.picker !== null;
	useEffect(() => {
		void actions.publish(
			scope,
			canCompare ? ["diff"] : [],
			canCompare ? { compareDiffId: diffId } : {},
		);
	}, [actions, scope, canCompare, diffId]);

	const compare = (from: string) =>
		void scopes.track(scope, request, async () => {
			await service.changeComparison(diffId, { kind: "attempt" });
			const result = await actions.request(
				"diff.compare",
				contextOf({
					threadId,
					threadPath,
					to: laterId,
					from,
					surface,
					...(mode ? { mode } : {}),
				}),
			);
			if (!result.ok) {
				const { code, title, hint } = result.failure;
				await service.changeComparison(diffId, {
					kind: "failed",
					failure: { from, code, title, hint: hint ?? null },
				});
			}
			return result;
		});
	const handlers: DiffComparisonHandlers = {
		onOpenPicker: (open) => void service.changeComparison(diffId, { kind: "open", open }),
		onCompare: compare,
		onOpenConnections: () => void actions.runById("settings.connections", contextOf({})),
		onCopyCommand: async (text) =>
			(await actions.runById("code.copy", contextOf({ text })))?.ok === true,
	};
	return { viewModel, handlers };
}
