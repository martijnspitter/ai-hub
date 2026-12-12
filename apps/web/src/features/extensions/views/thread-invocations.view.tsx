import { translate } from "@/core/i18n/translate";
import { useThreadInvocations } from "../use-cases/use-thread-invocations.use-case";

/**
 * Under a thread's messages, next to the activity line: the commands run in it and where each is (#668): queued, waiting
 * for the agent's runner, running, done (the answer is the agent's reply) or failed with the daemon's reason.
 */
export function ThreadInvocationsView({ threadId }: { threadId: string }) {
	const { viewModel } = useThreadInvocations(threadId);
	if (viewModel.lines.length === 0) {
		return null;
	}
	return (
		<ul
			aria-label={translate("extensions.invocation.list")}
			aria-live="polite"
			className="flex flex-col gap-1 pb-4"
		>
			{viewModel.lines.map((line) => (
				<li
					key={line.id}
					data-state={line.state}
					className={`flex items-center gap-2 text-sm ${line.state === "failed" ? "text-danger" : "text-ink-muted"}`}
				>
					<span
						aria-hidden="true"
						className={`size-2 shrink-0 rounded-full ${line.state === "failed" ? "bg-danger" : line.state === "done" ? "bg-ink-muted" : line.state === "waiting" ? "bg-warning" : "animate-pulse bg-accent"}`}
					/>
					<span>{line.text}</span>
					{line.note !== "" && <span>{line.note}</span>}
				</li>
			))}
		</ul>
	);
}
