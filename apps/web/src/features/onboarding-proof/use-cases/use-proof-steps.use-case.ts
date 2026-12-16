import { useEffect, useId } from "react";
import { contextOf } from "@/core/actions/action";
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
	useTestMessageDraftRepository,
} from "../repositories/use-proof.repository";
import { proofViewModel, sendStateOf } from "../services/proof.mapper";
import { ProofServiceToken } from "../services/proof.service";

/** While a test message waits for its answer the page reads the proof this often (the stand-in has no events). */
const proofPollMs = 1000;
/** How often "last seen" is worded again. */
const lastSeenTickMs = 30_000;

/**
 * The proof steps of the Get started page (#800): read when the page opens and when the person comes back to the tab
 * (a `hub` command in the terminal leaves no event), and again every second while a test message waits for its answer.
 * The hub decides every ✓; this words it, keeps the typed message and sends the test.
 */
export function useProofSteps() {
	const service = useInjected(ProofServiceToken);
	const actions = useInjected(ActionServiceToken);
	const scopes = useInjected(ViewScopeServiceToken);
	const scope = useId();
	const proof = useOnboardingProofRepository();
	const draft = useTestMessageDraftRepository(scope);
	const inView = useAppInViewRepository();
	const load = useLoadStatusRepository(scope, "proof");
	const send = useRequestStatusRepository(scope, "sendTest");
	const now = useNow(true, lastSeenTickMs);

	useEffect(() => {
		if (inView) {
			void scopes.track(scope, "proof", () => service.loadProof());
		}
	}, [scopes, scope, service, inView]);

	useEffect(() => () => void scopes.end(scope), [scopes, scope]);

	const steps = proof ? proofViewModel(proof, { now, draft, send: sendStateOf(send) }) : null;
	const watching = steps?.watching ?? false;
	useEffect(() => {
		if (!watching) {
			return;
		}
		const tick = setInterval(() => void service.loadProof(), proofPollMs);
		return () => clearInterval(tick);
	}, [watching, service]);

	return {
		viewModel: { status: steps ? ("ready" as const) : load, steps },
		handlers: {
			onRetry: () => void scopes.track(scope, "proof", () => service.loadProof()),
			onChangeTestMessage: (body: string) => void service.changeDraft(scope, body),
			onSendTest: () =>
				steps &&
				void scopes.track(scope, "sendTest", async () => {
					const sent = await actions.request(
						"onboarding.sendTest",
						contextOf({ body: steps.test.draft }),
					);
					if (sent.ok) {
						await service.loadProof();
					}
					return sent;
				}),
		},
	};
}
