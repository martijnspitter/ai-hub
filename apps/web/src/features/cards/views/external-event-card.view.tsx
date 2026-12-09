import type { ComponentProps } from "react";
import { cx } from "@/shared/lib/cx";
import { Badge, type BadgeTone } from "@/shared/ui/badge";
import { Icon } from "@/shared/ui/icon";

export interface ExternalEventCardProps extends Omit<ComponentProps<"section">, "title"> {
	readonly icon: "pullRequest" | "issue";
	/** "GitHub · Pull request acme/web-app#812 merged". */
	readonly line: string;
	/** Null for a comment, which has no state of its own. */
	readonly state: { readonly label: string; readonly tone: BadgeTone } | null;
	/** A Linear comment: its text (data) or what to say instead, and "edited"; null for any other entry. */
	readonly comment: {
		readonly body: string | null;
		readonly withheld: string | null;
		readonly edited: string | null;
	} | null;
	/** The item's title (the outside system's text, data); null without. */
	readonly title: string | null;
	/** "withheld: secret detected", in place of a title that held a secret; null otherwise. */
	readonly withheld: string | null;
	/** The item's page, an http(s) URL; null without. */
	readonly url: string | null;
}

/**
 * The `external_event@1` card (#636, #643): one compact event line from an outside system, marked with its source and
 * drawn apart from the people's messages (no author, no avatar, quiet colours). The title and a comment's text are
 * text, never markup. A comment folds under its line (`<details>`, open as it arrives).
 */
export function ExternalEventCardView({
	icon,
	line,
	state,
	comment,
	title,
	withheld,
	url,
	className,
	...props
}: ExternalEventCardProps) {
	const text = (
		<>
			<Icon name={icon} className="size-3.5" />
			<span>{line}</span>
		</>
	);
	// A comment's line is what folds it, so it is not a link: its issue's page is the title's link below it.
	const head = (
		<>
			{url && !comment ? (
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
			{state && <Badge tone={state.tone}>{state.label}</Badge>}
			{comment?.edited && <span>{comment.edited}</span>}
		</>
	);
	const lines = (
		<>
			{title && (
				<p className="break-words pl-5">
					{url && comment ? (
						<a
							href={url}
							target="_blank"
							rel="noopener noreferrer"
							className="underline decoration-line underline-offset-2 hover:text-ink"
						>
							{title}
						</a>
					) : (
						title
					)}
				</p>
			)}
			{withheld && <p className="pl-5 text-warning">{withheld}</p>}
		</>
	);
	return (
		<section
			data-card="external_event@1"
			data-event-line=""
			className={cx("flex flex-col gap-0.5 text-ink-muted text-xs", className)}
			{...props}
		>
			{comment ? (
				<details open className="group">
					<summary className="flex cursor-pointer flex-wrap items-center gap-x-2 gap-y-1">
						{head}
					</summary>
					{comment.body && (
						<p
							data-testid="event-comment"
							className="whitespace-pre-wrap break-words pl-5 text-ink"
						>
							{comment.body}
						</p>
					)}
					{comment.withheld && <p className="pl-5 text-warning">{comment.withheld}</p>}
					{lines}
				</details>
			) : (
				<>
					<p className="flex flex-wrap items-center gap-x-2 gap-y-1">{head}</p>
					{lines}
				</>
			)}
		</section>
	);
}
