import { useEffect, useId } from "react";
import { contextOf } from "@/core/actions/action";
import type { CommandResult } from "@/core/commands/command";
import { useInjected } from "@/core/di/use-injected";
import { useAppInViewRepository } from "@/core/repositories/use-app-in-view.repository";
import {
	useLoadStatusRepository,
	useRequestStatusRepository,
} from "@/core/repositories/use-request-status.repository";
import { ActionServiceToken } from "@/core/services/action.service";
import { ViewScopeServiceToken } from "@/core/services/view-scope.service";
import { useNow } from "@/shared/lib/use-now";
import {
	useOnboardingProofRepository,
	useProofChangesRepository,
	useProofMeRepository,
	useTestMessageDraftRepository,
} from "../repositories/use-proof.repository";
import { proofViewModel, sendStateOf } from "../services/proof.mapper";
import { ProofServiceToken } from "../services/proof.service";

/** How often "last seen" is worded again. */
const lastSeenTickMs = 30_000;

/**
 * The proof steps of the Get started page (#800): read when the page opens, after an event that can change it (the
 * runner reports, the message's session moves, the agent answers: it comes through the event stream, never by polling)
 * and when the person comes back to the tab (a `hub login` in the terminal leaves no event). The hub decides every ✓;
 * this words it, keeps the typed message and sends the test.
 *
 * The test is a normal message from the person to their agent: the conversation with it is started (it exists once
 * they have talked) and the message posted into it, as the chat's composer does.
 */
export function useProofSteps() {
	const service = useInjected(ProofServiceToken);
	const actions = useInjected(ActionServiceToken);
	const scopes = useInjected(ViewScopeServiceToken);
	const scope = useId();
	const proof = useOnboardingProofRepository();
	const draft = useTestMessageDraftRepository(scope);
	const me = useProofMeRepository();
	const changes = useProofChangesRepository();
	const inView = useAppInViewRepository();
	const load = useLoadStatusRepository(scope, "proof");
	const send = useRequestStatusRepository(scope, "sendTest");
	const now = useNow(true, lastSeenTickMs);

	// biome-ignore lint/correctness/useExhaustiveDependencies: an event (changes) or coming back (inView) reads it again
	useEffect(() => {
		if (inView) {
			void scopes.track(scope, "proof", () => service.loadProof());
		}
	}, [scopes, scope, service, changes, inView]);

	useEffect(() => () => void scopes.end(scope), [scopes, scope]);

	const steps = proof ? proofViewModel(proof, { now, draft, send: sendStateOf(send) }) : null;

	const sendTest = async (
		body: string,
		from: NonNullable<typeof me>,
	): Promise<CommandResult<unknown>> => {
		const started = await actions.request<string>(
			"conversation.start",
			contextOf({ handles: from.agentHandle }),
		);
		if (!started.ok) {
			return started;
		}
		const posted = await actions.request(
			"message.send",
			contextOf({
				kind: "direct",
				spaceId: started.value,
				threadId: "",
				body,
				authorType: from.actor.type,
				authorId: from.actor.id,
				authorHandle: from.actor.handle,
				authorName: from.actor.display_name,
				form: "true",
			}),
		);
		if (posted.ok) {
			// Once, so the stage shows at once: it moves on through the event stream, never by polling.
			await service.loadProof();
		}
		return posted;
	};

	return {
		viewModel: { status: steps ? ("ready" as const) : load, steps },
		handlers: {
			onRetry: () => void scopes.track(scope, "proof", () => service.loadProof()),
			onChangeTestMessage: (body: string) => void service.changeDraft(scope, body),
			onSendTest: () => {
				const body = steps?.test.draft.trim();
				if (!body || !me) {
					return;
				}
				void scopes.track(scope, "sendTest", () => sendTest(body, me));
			},
		},
	};
}
