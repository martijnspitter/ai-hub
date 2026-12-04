import { type ChangeEvent, type FormEvent, useEffect, useId } from "react";
import { contextOf } from "@/core/actions/action";
import { useInjected } from "@/core/di/use-injected";
import { translate } from "@/core/i18n/translate";
import {
	useLoadStatusRepository,
	useRequestStatusRepository,
} from "@/core/repositories/use-request-status.repository";
import { ActionServiceToken } from "@/core/services/action.service";
import { ViewScopeServiceToken } from "@/core/services/view-scope.service";
import {
	useHandoffAgentsRepository,
	useHandoffDraftRepository,
	useHandoffMeRepository,
} from "../repositories/use-handoffs.repository";
import {
	askableAgents,
	canRequest,
	closedDraft,
	handoffForm,
	handoffRequest,
	maxRepo,
	maxWhat,
} from "../services/handoffs.mapper";
import { HandoffsServiceToken } from "../services/handoffs.service";

/**
 * Asking another person's agent to take on work from a thread (#187): the "Hand off" action opens a form where the
 * requester picks the agent from the agents' profiles, says what to do and, optionally, in which repo. The hub decides
 * who may and tells the agent's owner; the thread then shows the handoff as a card, which the hub keeps up to date.
 */
export function useHandoffRequest(threadId: string) {
	const service = useInjected(HandoffsServiceToken);
	const actions = useInjected(ActionServiceToken);
	const scopes = useInjected(ViewScopeServiceToken);
	const scope = useId();
	const draft = useHandoffDraftRepository(scope);
	const agents = useHandoffAgentsRepository();
	const me = useHandoffMeRepository();
	const load = useLoadStatusRepository(scope, "agents");
	const request = useRequestStatusRepository(scope, "request");

	useEffect(() => () => void scopes.end(scope), [scopes, scope]);

	const form = handoffForm(draft);
	const options = askableAgents(agents ?? [], me);
	const picked = options.find((agent) => agent.handle === form.agent) ?? null;
	const loadAgents = () => void scopes.track(scope, "agents", () => service.loadAgents());
	return {
		viewModel: {
			open: form.open,
			agentsStatus: agents ? ("ready" as const) : load,
			options: options.map((agent) => ({
				handle: agent.handle,
				label: translate("handoffs.agentOption", { name: agent.name, handle: agent.handle }),
			})),
			picked: picked && {
				description: picked.description,
				repos: picked.repos.join(", "),
				tags: picked.tags.join(", "),
				owner: translate("handoffs.owner", { owner: picked.owner?.name ?? "" }),
			},
			form,
			maxWhat,
			maxRepo,
			sending: request === "pending",
			failed: request === "failed",
			canSubmit: canRequest(draft) && request !== "pending",
		},
		handlers: {
			onOpen: () => {
				void service.changeDraft(scope, { open: true });
				if (!agents) {
					loadAgents();
				}
			},
			onClose: () => void service.changeDraft(scope, closedDraft),
			onRetryAgents: loadAgents,
			onAgentChange: (event: ChangeEvent<HTMLSelectElement>) =>
				void service.changeDraft(scope, { agent: event.target.value }),
			onWhatChange: (event: ChangeEvent<HTMLTextAreaElement>) =>
				void service.changeDraft(scope, { what: event.target.value }),
			onRepoChange: (event: ChangeEvent<HTMLInputElement>) =>
				void service.changeDraft(scope, { repo: event.target.value }),
			onSubmit: (event: FormEvent<HTMLFormElement>) => {
				event.preventDefault();
				if (!canRequest(draft) || request === "pending") {
					return;
				}
				void scopes.track(scope, "request", async () => {
					const request = handoffRequest(threadId, draft);
					const result = await actions.request("handoff.create", contextOf({ ...request }));
					if (result.ok) {
						await service.changeDraft(scope, closedDraft);
					}
					return result;
				});
			},
		},
	};
}
