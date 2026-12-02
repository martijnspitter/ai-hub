import { Badge } from "@/shared/ui/badge";
import { useAgentPresence } from "../use-cases/use-agent-presence.use-case";

/** An agent's presence as a badge: working, idle, or offline · queued (its hint says what that means). */
export function AgentPresenceView({ agentId, name }: { agentId: string; name: string }) {
	const { viewModel } = useAgentPresence(agentId, name);
	if (viewModel.status === "loading") {
		return null;
	}
	return (
		<Badge tone={viewModel.tone} aria-label={viewModel.ariaLabel} title={viewModel.hint}>
			{viewModel.label}
		</Badge>
	);
}
