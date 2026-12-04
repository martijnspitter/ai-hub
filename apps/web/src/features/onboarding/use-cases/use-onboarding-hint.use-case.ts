import { useEffect, useId } from "react";
import { useInjected } from "@/core/di/use-injected";
import { useAppInViewRepository } from "@/core/repositories/use-app-in-view.repository";
import { ViewScopeServiceToken } from "@/core/services/view-scope.service";
import {
	useOnboardingChangesRepository,
	useOnboardingRepository,
} from "../repositories/use-onboarding.repository";
import { commandsOf, isDone } from "../services/onboarding.mapper";
import { OnboardingServiceToken } from "../services/onboarding.service";

/**
 * What an empty state needs to know about the person's onboarding: whether they are still on day one (the checklist
 * is visible), whether their machine is connected, and the commands that connect it, from the hub. Read like the page.
 */
export function useOnboardingHint() {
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

	return {
		viewModel: {
			dayOne: onboarding?.visible ?? false,
			runnerConnected: isDone(onboarding, "runner"),
			runnerCommands: commandsOf(onboarding, "runner"),
		},
	};
}
