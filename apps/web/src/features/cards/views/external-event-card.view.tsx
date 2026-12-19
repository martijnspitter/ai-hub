import type { ComponentProps, ReactNode } from "react";
import { cx } from "@/shared/lib/cx";
import { Icon } from "@/shared/ui/icon";
import { ReferenceLink } from "@/shared/ui/reference-link";
import { ReferenceTag } from "@/shared/ui/reference-tag";
import type { ExternalEventTag } from "../types/card.types";

export interface ExternalEventCardProps extends Omit<ComponentProps<"section">, "title"> {
	/** The glyph before a line without a tag. */
	readonly icon: "pullRequest" | "issue";
	/** "GitHub · merged", before the item's tag; "Linear · anna commented on ENG-1234" for a comment. */
	readonly line: string;
	/** The item as one reference tag with its state (and a finished CI); null for a comment, which has no state. */
	readonly tag: ExternalEventTag | null;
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

/** The tag's label in the item's link, opened through the app like a link in a message, or its page, or alone. */
function TagLink({ tag, children }: { tag: ExternalEventTag; children: ReactNode }) {
	if (tag.reference) {
		return (
			<ReferenceLink reference={tag.reference} className="hover:underline">
				{children}
			</ReferenceLink>
		);
	}
	if (tag.url) {
		return (
			<a href={tag.url} target="_blank" rel="noopener noreferrer" className="hover:underline">
				{children}
			</a>
		);
	}
	return <>{children}</>;
}

/**
 * The `external_event@1` card (#636, #643): one compact event line from an outside system, marked with its source and
 * drawn apart from the people's messages (no author, no avatar, quiet colours), with the item as one reference tag
 * (#729). The title and a comment's text are text, never markup. A comment folds under its line (`<details>`, open as it arrives).
 */
export function ExternalEventCardView({
	icon,
	line,
	tag,
	comment,
	title,
	withheld,
	url,
	className,
	...props
}: ExternalEventCardProps) {
	// With a tag the line is its words, and the tag's label is the link. A comment's line is what folds it, so it is not
	// a link: its issue's page is the title's link below it.
	const head = (
		<>
			{tag ? (
				<>
					<span>{line}</span>
					<ReferenceTag tag={tag.view} pullRequest={tag.reference?.key}>
						{(label) => <TagLink tag={tag}>{label}</TagLink>}
					</ReferenceTag>
				</>
			) : (
				<span className="inline-flex items-center gap-1.5">
					<Icon name={icon} className="size-3.5" />
					<span>{line}</span>
				</span>
			)}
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
