import { useEffect, useId } from "react";
import { contextOf } from "@/core/actions/action";
import { useInjected } from "@/core/di/use-injected";
import { translate } from "@/core/i18n/translate";
import { useSidebarPrefsRepository } from "@/core/repositories/use-sidebar-prefs.repository";
import { ActionServiceToken } from "@/core/services/action.service";
import { SidebarServiceToken } from "@/core/services/sidebar.service";
import { ViewScopeServiceToken } from "@/core/services/view-scope.service";
import {
	useWorkChangesRepository,
	useWorkStatusRepository,
} from "../repositories/use-work.repository";
import { swarmNavViewModel } from "../services/work.mapper";
import { WorkServiceToken } from "../services/work.service";

/**
 * The sidebar's live swarms, nested under your agent: three, then "n more". They are the work page's swarms
 * (`get_work_status`), read when the sidebar shows and again after any event that changes the work.
 */
export function useSwarmsNav() {
	const service = useInjected(WorkServiceToken);
	const sidebar = useInjected(SidebarServiceToken);
	const actions = useInjected(ActionServiceToken);
	const scopes = useInjected(ViewScopeServiceToken);
	const scope = useId();
	const status = useWorkStatusRepository();
	const changes = useWorkChangesRepository();
	const prefs = useSidebarPrefsRepository();

	// biome-ignore lint/correctness/useExhaustiveDependencies: an event that changes the work (changes) reads it again
	useEffect(() => {
		void scopes.track(scope, "swarms-nav", () => service.loadStatus());
	}, [scopes, scope, service, changes]);
	useEffect(() => {
		void sidebar.loadPrefs();
		return () => void scopes.end(scope);
	}, [sidebar, scopes, scope]);

	const nav = swarmNavViewModel(status?.swarms ?? []);
	return {
		viewModel: {
			visible: nav.total > 0,
			folded: prefs.folded.includes("swarms"),
			shown: nav.shown,
			moreLabel: nav.more > 0 ? translate("nav.swarms.more", { count: nav.more }) : null,
		},
		handlers: {
			onToggleSection: () =>
				void actions.runById("sidebar.toggleSection", contextOf({ section: "swarms" })),
		},
	};
}
