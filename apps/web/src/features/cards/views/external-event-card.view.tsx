import type { ComponentProps } from "react";
import { cx } from "@/shared/lib/cx";
import { Badge, type BadgeTone } from "@/shared/ui/badge";
import { Icon } from "@/shared/ui/icon";

export interface ExternalEventCardProps extends Omit<ComponentProps<"section">, "title"> {
	/** "GitHub · Pull request acme/web-app#812 merged". */
	readonly line: string;
	readonly state: { readonly label: string; readonly tone: BadgeTone };
	/** The item's title (the outside system's text, data); null without. */
	readonly title: string | null;
	/** "withheld: secret detected", in place of a title that held a secret; null otherwise. */
	readonly withheld: string | null;
	/** The item's page, an http(s) URL; null without. */
	readonly url: string | null;
}

/**
 * The `external_event@1` card (#636): one compact event line from an outside system, marked with its source and
 * drawn apart from the people's messages (no author, no avatar, quiet colours). The title is text, never markup.
 */
export function ExternalEventCardView({
	line,
	state,
	title,
	withheld,
	url,
	className,
	...props
}: ExternalEventCardProps) {
	const text = (
		<>
			<Icon name="pullRequest" className="size-3.5" />
			<span>{line}</span>
		</>
	);
	return (
		<section
			data-card="external_event@1"
			data-event-line=""
			className={cx("flex flex-col gap-0.5 text-ink-muted text-xs", className)}
			{...props}
		>
			<p className="flex flex-wrap items-center gap-x-2 gap-y-1">
				{url ? (
					<a
						href={url}
						target="_blank"
						rel="noopener noreferrer"
						className="inline-flex items-center gap-1.5 underline decoration-line underline-offset-2 hover:text-ink"
					>
						{text}
					</a>
				) : (
					<span className="inline-flex items-center gap-1.5">{text}</span>
				)}
				<Badge tone={state.tone}>{state.label}</Badge>
			</p>
			{title && <p className="break-words pl-5">{title}</p>}
			{withheld && <p className="pl-5 text-warning">{withheld}</p>}
		</section>
	);
}
