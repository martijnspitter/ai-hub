import { type FormEvent, useEffect, useId } from "react";
import { contextOf } from "@/core/actions/action";
import { useListSelection } from "@/core/actions/use-list-selection";
import { useInjected } from "@/core/di/use-injected";
import { translate } from "@/core/i18n/translate";
import { useLoadStatusRepository } from "@/core/repositories/use-request-status.repository";
import { ActionServiceToken } from "@/core/services/action.service";
import { ViewScopeServiceToken } from "@/core/services/view-scope.service";
import { withPanel } from "@/shared/lib/panel";
import { paths } from "@/shared/lib/paths";
import { useAgentDirectoryRepository } from "../repositories/use-profiles.repository";
import { panelAgent, toAgentPanel, toAgentRow } from "../services/agent-directory.mapper";
import { ProfilesServiceToken } from "../services/profiles.service";
import type { AgentFilter } from "../types/profiles.types";

/**
 * The agents directory (`/agents`): every active agent with its profile, optionally narrowed by `?expertise=` and
 * `?repo=` (the hub filters). Read when the page opens or the filter changes. The filter form only changes the URL
 * (`agents.filter`). The agents are a list (`j`/`k`/`enter`); `space` shows the selected one's summary in the side
 * panel, which is `?panel=agent:$agentId`, so it survives a reload; `Esc` closes it.
 */
export function useAgentDirectory(filter: AgentFilter, panel: string) {
	const service = useInjected(ProfilesServiceToken);
	const scopes = useInjected(ViewScopeServiceToken);
	const actions = useInjected(ActionServiceToken);
	const scope = useId();
	const directory = useAgentDirectoryRepository();
	const load = useLoadStatusRepository(scope, "directory");
	const { expertise, repo } = filter;

	useEffect(() => {
		void scopes.track(scope, "directory", () => service.loadDirectory({ expertise, repo }));
	}, [scopes, scope, service, expertise, repo]);

	// What was read answers the filter in the URL, not an earlier one.
	const current = directory?.filter.expertise === expertise && directory.filter.repo === repo;
	const narrowedBy = [expertise, repo].filter((part) => part !== "").join(", ");
	const profiles = current ? (directory?.agents ?? []) : [];
	const here = paths.agentsFor({ expertise, repo });
	const rows = profiles.map((agent) => toAgentRow(agent, { expertise, repo }));
	const selection = useListSelection(
		scope,
		rows.map((row) => ({ id: row.id, openPath: row.href, previewPath: row.previewHref })),
	);

	const shown = panelAgent(panel, profiles);
	const closePath = withPanel(here, null);
	const panelScope = `${scope}:panel`;
	useEffect(() => {
		void actions.publish(panelScope, shown ? ["agent-panel"] : [], { closePath });
	}, [actions, panelScope, shown, closePath]);
	// The panel has its own action scope (published again when it opens or closes); both end with the view.
	useEffect(
		() => () => {
			void scopes.end(scope);
			void scopes.end(`${scope}:panel`);
		},
		[scopes, scope],
	);

	return {
		viewModel: {
			status: directory && current ? ("ready" as const) : load,
			agents: rows,
			selectedId: selection.selectedId,
			narrowedBy: narrowedBy === "" ? null : translate("agents.narrowedBy", { filter: narrowedBy }),
			clearHref: paths.agents,
			expertise,
			repo,
			formKey: `${expertise}\n${repo}`,
			panel: shown ? toAgentPanel(shown, closePath) : null,
		},
		handlers: {
			...selection.handlers,
			onRetry: () =>
				void scopes.track(scope, "directory", () => service.loadDirectory({ expertise, repo })),
			// The form's fields are read at submit; only the URL changes, the page reads again for it.
			onFilter: (event: FormEvent<HTMLFormElement>) => {
				event.preventDefault();
				const fields = new FormData(event.currentTarget);
				const text = (name: string) => String(fields.get(name) ?? "").trim();
				void actions.runById(
					"agents.filter",
					contextOf({
						path: paths.agentsFor({ expertise: text("expertise"), repo: text("repo") }),
					}),
				);
			},
		},
	};
}
