import { useEffect, useId } from "react";
import { contextOf } from "@/core/actions/action";
import { useInjected } from "@/core/di/use-injected";
import { translate } from "@/core/i18n/translate";
import { useAppInViewRepository } from "@/core/repositories/use-app-in-view.repository";
import {
	useLoadStatusRepository,
	useRequestStatusRepository,
} from "@/core/repositories/use-request-status.repository";
import { ActionServiceToken } from "@/core/services/action.service";
import { ViewScopeServiceToken } from "@/core/services/view-scope.service";
import { useProofAvailableRepository } from "@/features/onboarding-proof";
import {
	useOnboardingChangesRepository,
	useOnboardingRepository,
} from "../repositories/use-onboarding.repository";
import { progressOf, stepsOf } from "../services/onboarding.mapper";
import { OnboardingServiceToken } from "../services/onboarding.service";

/** Items the proof steps replace (#800), while the page shows them. */
const replacedByProof: ReadonlySet<string> = new Set([
	"hub_login",
	"runner",
	"first_message",
	"first_answer",
]);

/**
 * The "Get started" page (`/get-started`): the person's checklist, ticked by the hub from what happened. It is read
 * when the page opens, after an event that can change it, and when the person comes back to the tab (a `hub login`
 * in the terminal leaves no event).
 *
 * Where the proof steps are on (the dev server and the e2e build, until the hub sends them: #800 part 2), they replace
 * the items they prove and read their own state (`features/onboarding-proof`).
 */
export function useGetStarted() {
	const service = useInjected(OnboardingServiceToken);
	const actions = useInjected(ActionServiceToken);
	const scopes = useInjected(ViewScopeServiceToken);
	const scope = useId();
	const onboarding = useOnboardingRepository();
	const changes = useOnboardingChangesRepository();
	const inView = useAppInViewRepository();
	const load = useLoadStatusRepository(scope, "onboarding");
	const dismiss = useRequestStatusRepository(scope, "dismiss");
	const proofOn = useProofAvailableRepository();

	// biome-ignore lint/correctness/useExhaustiveDependencies: an event (changes) or coming back (inView) reads it again
	useEffect(() => {
		if (inView) {
			void scopes.track(scope, "onboarding", () => service.loadOnboarding());
		}
	}, [scopes, scope, service, changes, inView]);

	useEffect(() => () => void scopes.end(scope), [scopes, scope]);

	const steps = onboarding ? stepsOf(onboarding) : { required: [], more: [] };
	const required = proofOn
		? steps.required.filter((step) => !replacedByProof.has(step.key))
		: steps.required;
	const progress = onboarding ? progressOf(onboarding) : { done: 0, total: 0 };
	return {
		viewModel: {
			status: onboarding ? ("ready" as const) : load,
			hubUrl: onboarding?.hubUrl ?? "",
			required,
			proofOn,
			more: steps.more,
			progress: translate("onboarding.progress", progress),
			allDone: onboarding?.done ?? false,
			dismissed: onboarding?.dismissed ?? false,
			canDismiss: onboarding !== null && !onboarding.dismissed && dismiss !== "pending",
			dismissFailed: dismiss === "failed",
		},
		handlers: {
			onRetry: () => void scopes.track(scope, "onboarding", () => service.loadOnboarding()),
			onRunAction: (id: string) => void actions.runById(id, contextOf({})),
			onDismiss: () =>
				void scopes.track(scope, "dismiss", () =>
					actions.request("onboarding.dismiss", contextOf({})),
				),
		},
	};
}
