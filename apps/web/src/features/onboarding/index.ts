// Public surface of the onboarding feature (#260): the "Get started" checklist at `/get-started`, its entry point
// card, and the empty states that point people to it.

export { onboardingActions } from "./actions/onboarding.action";
export { registerOnboardingFeature } from "./onboarding.feature";
export { type OnboardingRootState, onboardingReducer } from "./store/onboarding.slice";
export { onboardingEventTypes } from "./store/onboarding-events";
export { GetStartedView } from "./views/get-started.view";
export { GetStartedCardView } from "./views/get-started-card.view";
export { GetStartedNavView } from "./views/get-started-nav.view";
export { InboxEmptyView } from "./views/inbox-empty.view";
export { RunnerCommandsView } from "./views/runner-commands.view";
export { SelfChatEmptyView } from "./views/self-chat-empty.view";
