import { useEffect, useId } from "react";
import { useInjected } from "@/core/di/use-injected";
import { translate } from "@/core/i18n/translate";
import { useLoadStatusRepository } from "@/core/repositories/use-request-status.repository";
import { ViewScopeServiceToken } from "@/core/services/view-scope.service";
import {
	useArtifactFailuresRepository,
	useArtifactsRepository,
} from "../repositories/use-artifacts.repository";
import { toDesignTile } from "../services/design-card.mapper";
import { DesignsServiceToken } from "../services/designs.service";
import type { DesignCardEntry } from "../types/design.types";

/** One variant of a `design@1` card: reads its artifact (is it withdrawn?) and says what the tile shows. */
export function useDesignTile(entry: DesignCardEntry, siblings: readonly string[]) {
	const service = useInjected(DesignsServiceToken);
	const scopes = useInjected(ViewScopeServiceToken);
	const scope = useId();
	const artifacts = useArtifactsRepository();
	const failures = useArtifactFailuresRepository();
	const load = useLoadStatusRepository(scope, "artifact");

	useEffect(() => {
		void scopes.track(scope, "artifact", () => service.loadArtifact(entry.id));
		return () => void scopes.end(scope);
	}, [service, scopes, scope, entry.id]);

	return {
		viewModel: toDesignTile({
			entry,
			siblings,
			artifact: artifacts[entry.id],
			failed: load === "failed",
			failureCode: failures[entry.id],
			openLabel: translate("designs.tile.open", { name: entry.name }),
		}),
		handlers: {},
	};
}
