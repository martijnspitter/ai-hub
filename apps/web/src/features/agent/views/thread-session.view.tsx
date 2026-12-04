import { translate } from "@/core/i18n/translate";
import { Badge } from "@/shared/ui/badge";
import { useThreadSession } from "../use-cases/use-thread-session.use-case";

/** Your agent's session in this thread: its state, harness and repo, and who holds it. Nothing without one. */
export function ThreadSessionView({ threadId }: { threadId: string }) {
	const { viewModel } = useThreadSession(threadId);
	const session = viewModel.session;
	if (!session) {
		return <p className="text-ink-muted text-sm">{translate("panel.session.none")}</p>;
	}
	return (
		<div className="flex flex-col gap-1 text-sm">
			<div className="flex items-center gap-2">
				<Badge tone={session.tone}>{session.state}</Badge>
				<span className="text-ink-muted">{session.harness}</span>
			</div>
			{session.repo && <span className="text-ink-muted text-xs">{session.repo}</span>}
			{session.heldBy && <span className="text-ink-muted text-xs">{session.heldBy}</span>}
			{session.note && (
				<p className="whitespace-pre-line text-xs" data-testid="session-note">
					{session.note}
				</p>
			)}
			<span className="text-ink-muted text-xs">{session.updated}</span>
		</div>
	);
}
