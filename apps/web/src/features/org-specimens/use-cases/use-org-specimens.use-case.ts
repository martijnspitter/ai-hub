import { useMemo } from "react";
import { translate } from "@/core/i18n/translate";
import { orgSpecimens } from "../services/org-samples.mapper";

/** The workshop's specimens of Settings → Hub → Org (ADR-0035): sample data only. */
export function useOrgSpecimens() {
	const viewModel = useMemo(
		() => ({
			title: translate("org.specimens.title"),
			description: translate("org.specimens.description"),
			...orgSpecimens(),
		}),
		[],
	);
	return { viewModel, handlers: {} };
}
