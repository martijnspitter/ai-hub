import { type ChangeEvent, type FormEvent, useEffect, useId } from "react";
import { contextOf } from "@/core/actions/action";
import { useInjected } from "@/core/di/use-injected";
import { translate } from "@/core/i18n/translate";
import { useRequestStatusRepository } from "@/core/repositories/use-request-status.repository";
import { ActionServiceToken } from "@/core/services/action.service";
import { ViewScopeServiceToken } from "@/core/services/view-scope.service";
import {
	useHandoffAgentsRepository,
	useHandoffDraftRepository,
} from "../repositories/use-handoffs.repository";
import {
	canRequest,
	closedDraft,
	handoffForm,
	handoffRequest,
	maxRepo,
	maxWhat,
	pickedAgent,
} from "../services/handoffs.mapper";
import { HandoffsServiceToken } from "../services/handoffs.service";

/**
 * Asking another person's agent to take on work from a thread (#187, #449): the "Hand off" action opens the command
 * centre in the `handoff.agent` view, where the requester picks the agent (its expertise is what they choose by); `↵`
 * there opens this form, a dialog, with the agent as fixed text. They say what to do and, optionally, in which repo.
 * The hub decides who may and tells the agent's owner; the thread then shows the handoff as a card.
 */
export function useHandoffRequest(threadId: string) {
	const service = useInjected(HandoffsServiceToken);
	const actions = useInjected(ActionServiceToken);
	const scopes = useInjected(ViewScopeServiceToken);
	const scope = useId();
	const draft = useHandoffDraftRepository(threadId);
	const agents = useHandoffAgentsRepository();
	const request = useRequestStatusRepository(scope, "request");

	useEffect(() => () => void scopes.end(scope), [scopes, scope]);

	const form = handoffForm(draft);
	const agent = pickedAgent(agents, form.agent);
	return {
		viewModel: {
			open: form.open,
			agent: agent && translate("handoffs.agentOption", { name: agent.name, handle: agent.handle }),
			form,
			maxWhat,
			maxRepo,
			sending: request === "pending",
			failed: request === "failed",
			canSubmit: canRequest(draft) && request !== "pending",
		},
		handlers: {
			onOpen: () =>
				void actions.runById("handoff.choose", contextOf({ threadId, threadInChannel: "true" })),
			onClose: () => void service.changeDraft(threadId, closedDraft),
			onWhatChange: (event: ChangeEvent<HTMLTextAreaElement>) =>
				void service.changeDraft(threadId, { what: event.target.value }),
			onRepoChange: (event: ChangeEvent<HTMLInputElement>) =>
				void service.changeDraft(threadId, { repo: event.target.value }),
			onSubmit: (event: FormEvent<HTMLFormElement>) => {
				event.preventDefault();
				if (!canRequest(draft) || request === "pending") {
					return;
				}
				void scopes.track(scope, "request", async () => {
					const request = handoffRequest(threadId, draft);
					const result = await actions.request("handoff.create", contextOf({ ...request }));
					if (result.ok) {
						await service.changeDraft(threadId, closedDraft);
					}
					return result;
				});
			},
		},
	};
}
