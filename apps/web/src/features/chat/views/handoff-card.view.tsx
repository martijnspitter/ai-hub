import type { ComponentProps } from "react";
import { cx } from "@/shared/lib/cx";
import { Badge, type BadgeTone } from "@/shared/ui/badge";

export interface HandoffCardStep {
	readonly key: string;
	readonly label: string;
	readonly status: "done" | "current" | "pending" | "failed";
}

export interface HandoffCardLabels {
	readonly steps: string;
	readonly pullRequest: string;
}

export interface HandoffCardProps extends Omit<ComponentProps<"section">, "title"> {
	/** "Anna asks Bob's agent". */
	readonly title: string;
	/** The state in words, e.g. "Working", and its tone. */
	readonly state: string;
	readonly tone: BadgeTone;
	readonly what: string;
	/** The repo, in words ("Repo: github.com/acme/api"); null without. */
	readonly repo: string | null;
	/** How the owner accepted it, in words; null before. */
	readonly mode: string | null;
	readonly steps: readonly HandoffCardStep[];
	readonly summary: string | null;
	/** The pull request: an http(s) URL, or null. */
	readonly pullRequest: string | null;
	readonly labels: HandoffCardLabels;
}

const stepTones: Record<HandoffCardStep["status"], BadgeTone> = {
	done: "success",
	current: "accent",
	pending: "neutral",
	failed: "danger",
};

/**
 * The `handoff@1` card (ADR-0026, #187): a handoff and where it stands, from requested to done or failed. The hub
 * updates it in place; it has no buttons (the agent's owner answers on their own approval card).
 */
export function HandoffCardView({
	title,
	state,
	tone,
	what,
	repo,
	mode,
	steps,
	summary,
	pullRequest,
	labels,
	className,
	...props
}: HandoffCardProps) {
	return (
		<section
			data-card="handoff@1"
			className={cx(
				"flex max-w-xl flex-col gap-1.5 rounded-panel border border-line bg-surface-sunken px-3 py-2 text-sm",
				className,
			)}
			{...props}
		>
			<header className="flex flex-wrap items-center gap-2">
				<Badge tone={tone}>{state}</Badge>
				<h4 className="font-medium">{title}</h4>
				{mode && <span className="text-ink-muted text-xs">{mode}</span>}
			</header>
			<p className="break-words">{what}</p>
			{repo && <p className="break-words text-ink-muted text-xs">{repo}</p>}
			<ol aria-label={labels.steps} className="flex flex-wrap items-center gap-1.5">
				{steps.map((step) => (
					<li
						key={step.key}
						aria-current={step.status === "current" ? "step" : undefined}
						data-step-status={step.status}
					>
						<Badge tone={stepTones[step.status]}>{step.label}</Badge>
					</li>
				))}
			</ol>
			{summary && <p className="break-words text-ink-muted">{summary}</p>}
			{pullRequest && (
				<a
					href={pullRequest}
					target="_blank"
					rel="noopener noreferrer"
					className="self-start break-all text-accent-strong underline"
				>
					{labels.pullRequest}
				</a>
			)}
		</section>
	);
}
