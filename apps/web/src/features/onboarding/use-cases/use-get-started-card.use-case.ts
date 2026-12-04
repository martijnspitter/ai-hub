import { useEffect, useId } from "react";
import { useInjected } from "@/core/di/use-injected";
import { translate } from "@/core/i18n/translate";
import { useAppInViewRepository } from "@/core/repositories/use-app-in-view.repository";
import { ViewScopeServiceToken } from "@/core/services/view-scope.service";
import {
	useOnboardingChangesRepository,
	useOnboardingRepository,
} from "../repositories/use-onboarding.repository";
import { nextStepOf, progressOf } from "../services/onboarding.mapper";
import { OnboardingServiceToken } from "../services/onboarding.service";

/**
 * The entry point to the checklist, a card on the home page: only while the checklist is visible (not dismissed, not
 * done). Where it lives is one place (`GetStartedCardView` in `features/work`'s page), easy to move when the sidebar
 * decision (#252) is made.
 */
export function useGetStartedCard() {
	const service = useInjected(OnboardingServiceToken);
	const scopes = useInjected(ViewScopeServiceToken);
	const scope = useId();
	const onboarding = useOnboardingRepository();
	const changes = useOnboardingChangesRepository();
	const inView = useAppInViewRepository();

	// biome-ignore lint/correctness/useExhaustiveDependencies: an event (changes) or coming back (inView) reads it again
	useEffect(() => {
		if (inView) {
			void scopes.track(scope, "onboarding", () => service.loadOnboarding());
		}
		return () => void scopes.end(scope);
	}, [scopes, scope, service, changes, inView]);

	const next = onboarding?.visible ? nextStepOf(onboarding) : null;
	return {
		viewModel: {
			visible: onboarding?.visible ?? false,
			progress: onboarding ? translate("onboarding.progress", progressOf(onboarding)) : "",
			shortProgress: onboarding
				? translate("onboarding.progress.short", progressOf(onboarding))
				: "",
			next: next ? translate("onboarding.card.next", { step: next.label }) : null,
		},
	};
}
