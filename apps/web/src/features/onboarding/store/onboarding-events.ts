export const ONBOARDING_DISMISSED = "onboarding.dismissed";

/**
 * What can tick an item or change who sees one: the hub derives the checklist from these, so any of them counts as a
 * change and the views that show it read it again. Others' messages and joins count too (the event doesn't say whose
 * it is to the client); the hub answers cheaply and a finished or dismissed checklist stops being read.
 */
export const onboardingEventTypes = [
	"user.joined",
	"user.role_changed",
	"agent.registered",
	"agent.profile_updated",
	"runner.registered",
	"direct_conversation.created",
	"message.posted",
	"space.member_joined",
	ONBOARDING_DISMISSED,
] as const;
