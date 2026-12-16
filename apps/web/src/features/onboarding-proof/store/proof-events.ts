/**
 * What can change the proof: the runner coming, going or reporting its setup, the test message and its session (picked
 * up, working, failed, waiting for a limit), the agent's answer and the ask of a usage limit. The hub derives the proof
 * from these, so any of them counts as a change and the page reads it again. A CLI sign-in is no event: the page also
 * reads when the person comes back to the tab.
 */
export const proofEventTypes = [
	"runner.registered",
	"runner.revoked",
	"runner.presence_changed",
	"runner.inventory_reported",
	"message.posted",
	"thread_session.started",
	"thread_session.held",
	"thread_session.released",
	"thread.agent_activity_changed",
	"ask.created",
] as const;
