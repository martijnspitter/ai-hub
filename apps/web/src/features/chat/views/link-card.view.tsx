import type { ComponentProps } from "react";
import { cx } from "@/shared/lib/cx";
import { Badge, type BadgeTone } from "@/shared/ui/badge";

export interface LinkCardProps extends Omit<ComponentProps<"section">, "title"> {
	/** What it is in words, e.g. "Pull request". */
	readonly kind: string;
	/** Where it is, e.g. "acme/web-app#42"; empty when the card doesn't say. */
	readonly where: string;
	readonly title: string;
	/** An http(s) URL. */
	readonly url: string;
	/** Its state in words, e.g. "Merged", and its tone; null when the card doesn't say. */
	readonly state: { readonly label: string; readonly tone: BadgeTone } | null;
}

/** The `link@1` card (ADR-0026, #89): a pull request, issue, commit or deploy, linked. */
export function LinkCardView({
	kind,
	where,
	title,
	url,
	state,
	className,
	...props
}: LinkCardProps) {
	return (
		<section
			data-card="link@1"
			className={cx(
				"flex max-w-xl flex-col gap-0.5 rounded-panel border border-line bg-surface-sunken px-3 py-2 text-sm",
				className,
			)}
			{...props}
		>
			<p className="flex flex-wrap items-center gap-2 text-ink-muted text-xs">
				<span>{kind}</span>
				{where && <span>{where}</span>}
				{state && <Badge tone={state.tone}>{state.label}</Badge>}
			</p>
			<a
				href={url}
				target="_blank"
				rel="noopener noreferrer"
				className="break-words font-medium text-accent-strong underline"
			>
				{title}
			</a>
		</section>
	);
}
