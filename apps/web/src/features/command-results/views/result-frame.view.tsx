import type { ReactNode } from "react";
import { translate } from "@/core/i18n/translate";
import { cx } from "@/shared/lib/cx";
import { Badge } from "@/shared/ui/badge";
import { Button } from "@/shared/ui/button";
import type { ResultFrameViewModel } from "../types/command-result.types";
import { ResultTag } from "./result-elements.view";

/**
 * The frame of a command result (ADR-0038 amendment 2, point 1): the command and what it ran on, who asked and which agent
 * answered, the state or the outcome, the agent's headline, and what you can do next. The sections go inside.
 */
export function ResultFrameView({
	frame,
	children,
	actions,
}: {
	frame: ResultFrameViewModel;
	children?: ReactNode;
	/** The frame's actions as the live card draws them; without, the workshop's specimen buttons. */
	actions?: ReactNode;
}) {
	const answered = frame.state === "done" || frame.state === "superseded";
	return (
		<article
			aria-label={translate("commandResult.label", { command: frame.command })}
			data-command-result={frame.state}
			className={cx(
				"flex flex-col gap-3 rounded-panel border border-line bg-surface p-4 shadow-panel",
				frame.state === "failed" && "border-danger",
				frame.state === "superseded" && "opacity-70",
			)}
		>
			<header className="flex flex-col gap-1.5">
				<div className="flex flex-wrap items-center gap-2">
					<code className="rounded-control bg-accent-soft px-1.5 py-0.5 font-mono font-semibold text-accent-strong text-sm">
						{frame.command}
					</code>
					{frame.title && <span className="font-medium text-ink text-sm">{frame.title}</span>}
					{frame.version && <span className="text-ink-muted text-xs">{frame.version}</span>}
					{frame.subjects.map((subject) => (
						<ResultTag key={subject.key} reference={subject} />
					))}
				</div>
				<div className="flex flex-wrap items-center justify-between gap-2">
					<span className="text-ink-muted text-xs">{frame.meta}</span>
					<span className="flex items-center gap-2">
						{frame.outcome && <Badge tone={frame.outcome.tone}>{frame.outcome.label}</Badge>}
						{(!answered || frame.state === "superseded") && (
							<Badge tone={frame.stateTone} data-result-state={frame.state}>
								{frame.state === "running" && (
									<span
										aria-hidden="true"
										className="size-1.5 animate-pulse rounded-full bg-accent"
									/>
								)}
								{frame.stateLabel}
							</Badge>
						)}
					</span>
				</div>
			</header>
			{frame.headline && (
				<p className="font-medium text-base text-ink leading-6">{frame.headline}</p>
			)}
			{frame.reason && <p className="text-danger text-sm">{frame.reason}</p>}
			{children}
			{frame.actions.length > 0 && (
				<footer className="flex flex-wrap justify-end gap-2 border-line-soft border-t pt-3">
					{actions === undefined
						? frame.actions.map((action) => (
								<Button key={action.key} variant="ghost" className="px-2 py-1 text-xs">
									{action.label}
								</Button>
							))
						: actions}
				</footer>
			)}
		</article>
	);
}
