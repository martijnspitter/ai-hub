import type { ComponentProps } from "react";
import { cx } from "@/shared/lib/cx";
import { Badge, type BadgeTone } from "@/shared/ui/badge";

export interface StatusCardStep {
	readonly key: string;
	readonly title: string;
	/** The step's state in words, e.g. "Done". */
	readonly state: string;
	readonly tone: BadgeTone;
}

export interface StatusCardProps extends Omit<ComponentProps<"section">, "title"> {
	readonly title: string;
	/** The work's state in words, e.g. "Working". */
	readonly state: string;
	readonly tone: BadgeTone;
	readonly steps: readonly StatusCardStep[];
	/** Where the work is (an http(s) URL), or null. */
	readonly link: { readonly label: string; readonly url: string } | null;
}

/** The `status@1` card (ADR-0026, #87): where a piece of work stands, its steps and where it is. Edited in place. */
export function StatusCardView({
	title,
	state,
	tone,
	steps,
	link,
	className,
	...props
}: StatusCardProps) {
	return (
		<section
			data-card="status@1"
			className={cx(
				"flex max-w-xl flex-col gap-1.5 rounded-panel border border-line bg-surface-sunken px-3 py-2 text-sm",
				className,
			)}
			{...props}
		>
			<header className="flex flex-wrap items-center gap-2">
				<Badge tone={tone}>{state}</Badge>
				<h4 className="font-medium">{title}</h4>
			</header>
			{steps.length > 0 && (
				<ol className="flex flex-col gap-0.5">
					{steps.map((step) => (
						<li key={step.key} className="flex items-center gap-2">
							<Badge tone={step.tone}>{step.state}</Badge>
							<span className="break-words">{step.title}</span>
						</li>
					))}
				</ol>
			)}
			{link && (
				<a
					href={link.url}
					target="_blank"
					rel="noopener noreferrer"
					className="self-start text-accent-strong underline"
				>
					{link.label}
				</a>
			)}
		</section>
	);
}
