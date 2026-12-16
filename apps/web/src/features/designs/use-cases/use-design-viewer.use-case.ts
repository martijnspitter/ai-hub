import { useEffect, useId } from "react";
import { useInjected } from "@/core/di/use-injected";
import { useLoadStatusRepository } from "@/core/repositories/use-request-status.repository";
import { ViewScopeServiceToken } from "@/core/services/view-scope.service";
import { isMacPlatform } from "@/shared/lib/platform";
import {
	useArtifactFailuresRepository,
	useArtifactsRepository,
} from "../repositories/use-artifacts.repository";
import { useDesignViewerRepository } from "../repositories/use-design-viewer.repository";
import { toDesignViewerViewModel } from "../services/design-viewer.mapper";
import { DesignsServiceToken } from "../services/designs.service";
import { useDesignViewerKeys } from "./use-design-viewer-keys.use-case";

/**
 * The full-size view of a design (#786): reads the artifact, then its versions and the card's other designs, and draws
 * it at the chosen width, or two versions side by side. Width and comparison are the view's own state (a slice by scope);
 * its keys (`1` `2` `3` widths, `[` `]` variants, `,` `.` versions, `v` compare, `b` back) are actions, published with
 * the links they lead to.
 */
export function useDesignViewer(id: string, variantIds: readonly string[]) {
	const service = useInjected(DesignsServiceToken);
	const scopes = useInjected(ViewScopeServiceToken);
	const scope = useId();
	const artifacts = useArtifactsRepository();
	const failures = useArtifactFailuresRepository();
	const viewer = useDesignViewerRepository(scope);
	const load = useLoadStatusRepository(scope, `artifact:${id}`);

	useEffect(() => {
		void scopes.track(scope, `artifact:${id}`, () => service.loadArtifact(id));
	}, [service, scopes, scope, id]);

	// Once the artifact is known, its other versions and the card's other designs (their names, their frames).
	const known = artifacts[id] !== undefined;
	const related = [...new Set([...variantIds, ...(artifacts[id]?.versions ?? [])])]
		.filter((other) => other !== id)
		.join(",");
	useEffect(() => {
		if (!known) {
			return;
		}
		for (const other of related === "" ? [] : related.split(",")) {
			void scopes.track(scope, `artifact:${other}`, () => service.loadArtifact(other));
		}
	}, [service, scopes, scope, known, related]);
	useEffect(() => () => void scopes.end(scope), [scopes, scope]);

	const viewModel = toDesignViewerViewModel({
		id,
		variantIds,
		artifacts,
		failed: load === "failed",
		failureCode: failures[id],
		viewer,
		mac: isMacPlatform(),
	});

	const handlers = useDesignViewerKeys(scope, id, viewModel);
	return { viewModel, handlers };
}
