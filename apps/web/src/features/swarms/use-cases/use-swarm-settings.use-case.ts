import { type ChangeEvent, type FormEvent, useEffect, useId } from "react";
import { contextOf } from "@/core/actions/action";
import { useInjected } from "@/core/di/use-injected";
import {
	useLoadStatusRepository,
	useRequestStatusRepository,
} from "@/core/repositories/use-request-status.repository";
import { ActionServiceToken } from "@/core/services/action.service";
import { ViewScopeServiceToken } from "@/core/services/view-scope.service";
import {
	useSwarmSettingsDraftRepository,
	useSwarmSettingsRepository,
} from "../repositories/use-swarms.repository";
import {
	swarmSettingsChange,
	swarmSettingsForm,
	swarmSettingsProblem,
	toSwarmSettingsSaveContext,
} from "../services/swarms.mapper";
import { SwarmsServiceToken } from "../services/swarms.service";

/**
 * How your agent's swarms run (#191): the models its own turns and its sub-agents run on, and how many sub-agents a swarm
 * may have at work. Only you (the owner) see this page; the hub decides who may save (`set_swarm_settings` is owner-only).
 * The form keeps what was typed until it matches the settings again.
 */
export function useSwarmSettings() {
	const service = useInjected(SwarmsServiceToken);
	const actions = useInjected(ActionServiceToken);
	const scopes = useInjected(ViewScopeServiceToken);
	const scope = useId();
	const settings = useSwarmSettingsRepository();
	const draft = useSwarmSettingsDraftRepository(scope);
	const load = useLoadStatusRepository(scope, "settings");
	const save = useRequestStatusRepository(scope, "save");

	useEffect(() => {
		void scopes.track(scope, "settings", () => service.loadSettings());
		return () => void scopes.end(scope);
	}, [scopes, scope, service]);

	const change = settings ? swarmSettingsChange(settings, draft) : {};
	const problem = settings ? swarmSettingsProblem(settings, draft) : null;
	const dirty = Object.keys(change).length > 0;
	return {
		viewModel: {
			status: settings ? ("ready" as const) : load,
			form: settings ? swarmSettingsForm(settings, draft) : null,
			hubMax: settings?.hubMaxSubAgents ?? 0,
			problem,
			saving: save === "pending",
			saveFailed: save === "failed",
			canSave: dirty && problem === null && save !== "pending",
		},
		handlers: {
			onRetry: () => void scopes.track(scope, "settings", () => service.loadSettings()),
			onModelChange: (event: ChangeEvent<HTMLInputElement>) =>
				void service.changeDraft(scope, { model: event.target.value }),
			onSubAgentModelChange: (event: ChangeEvent<HTMLInputElement>) =>
				void service.changeDraft(scope, { subAgentModel: event.target.value }),
			onMaxSubAgentsChange: (event: ChangeEvent<HTMLInputElement>) =>
				void service.changeDraft(scope, { maxSubAgents: event.target.value }),
			onSubmit: (event: FormEvent<HTMLFormElement>) => {
				event.preventDefault();
				if (dirty && problem === null && save !== "pending") {
					void scopes.track(scope, "save", () =>
						actions.request("swarmSettings.save", contextOf(toSwarmSettingsSaveContext(change))),
					);
				}
			},
		},
	};
}
