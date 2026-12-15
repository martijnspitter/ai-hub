// The reference tag (#729): one tag per pull request or issue, with its state and its CI inside it, and unlike every
// other tag (`Badge`). The owner's pick (Dec 14): a pull request is a split tag (its label | its state | its CI), an issue
// (GitHub or Linear) a rail, a stub with a stripe in its state's colour, the circle-dot glyph (a check once closed, the
// owner's correction) and its state in words.
// The look follows the kind; callers don't choose it. Colour is never the only signal: the state is in words, a pull
// request's state has its own glyph, and CI has a glyph, a title (hover) and words for assistive technology. No copy
// inside: the caller passes every word.
import type { ReactNode } from "react";
import { cx } from "../lib/cx";
import type { BadgeTone } from "./badge";
import { Icon, type IconName } from "./icon";

/** What the tag points at: a pull request, an issue (GitHub or Linear), or a GitHub item of unknown kind. */
export type ReferenceTagKind = "pull" | "issue" | "either";

export interface ReferenceTagState {
	/** "Merged", "In progress": the provider's word, translated where it is ours. */
	readonly label: string;
	readonly tone: BadgeTone;
	/**
	 * The state's glyph: a pull request's (a merge, a crossed pull request…) beside the word in the split tag; an
	 * issue's (the circle dot while open, the check once closed) in place of the kind glyph in the rail.
	 */
	readonly icon?: IconName;
}

type ReferenceTagCIStatus = "passed" | "failed" | "running";

export interface ReferenceTagCI {
	readonly status: ReferenceTagCIStatus;
	/** The whole result in words, for hover and assistive technology: "CI failed · 2 of 5". */
	readonly label: string;
	/** What fits in the tag: "CI", "2/5". */
	readonly short: string;
}

/** Everything a tag shows but its label: what the mappers give. */
export interface ReferenceTagViewModel {
	readonly kind: ReferenceTagKind;
	/** "Pull request", "Linear issue": said before the label to assistive technology, and the kind glyph's title. */
	readonly kindLabel: string;
	/** Null while the state is unknown: the tag without its state part. */
	readonly state: ReferenceTagState | null;
	/** A pull request's checks; null when the hub knows of none. */
	readonly ci: ReferenceTagCI | null;
}

const kindIcons: Record<ReferenceTagKind, IconName> = {
	pull: "pullRequest",
	issue: "issue",
	either: "link",
};

const ciLooks: Record<ReferenceTagCIStatus, { icon: IconName; tone: BadgeTone }> = {
	passed: { icon: "check", tone: "success" },
	failed: { icon: "close", tone: "danger" },
	running: { icon: "running", tone: "neutral" },
};

const toneText: Record<BadgeTone, string> = {
	neutral: "text-ink-muted",
	accent: "text-accent-strong",
	success: "text-success",
	warning: "text-warning",
	danger: "text-danger",
};

const toneSoft: Record<BadgeTone, string> = {
	neutral: "bg-surface-sunken",
	accent: "bg-accent-soft",
	success: "bg-success-soft",
	warning: "bg-warning-soft",
	danger: "bg-danger-soft",
};

const toneRail: Record<BadgeTone, string> = {
	neutral: "border-l-ink-muted",
	accent: "border-l-accent",
	success: "border-l-success",
	warning: "border-l-warning",
	danger: "border-l-danger",
};

export interface ReferenceTagProps {
	readonly tag: ReferenceTagViewModel;
	/** The item's key (`acme/web-app#12`, `linear:ENG-1234`): marks the state and CI parts for tests and styles. */
	readonly itemKey?: string | undefined;
	/** The label: the link (`ReferenceLink`) or its text. */
	readonly children: ReactNode;
	readonly className?: string;
}

type BodyProps = Omit<ReferenceTagProps, "className">;

const hidden = "sr-only";
const glyph = "size-3.5";
const labelClass = "min-w-0 truncate font-mono";

/** The CI part: its mark and its count. */
function CIMark({
	ci,
	itemKey,
	className,
}: {
	ci: ReferenceTagCI;
	itemKey: string | undefined;
	className?: string;
}) {
	const look = ciLooks[ci.status];
	return (
		<span
			title={ci.label}
			data-reference-tag-ci={ci.status}
			data-reference-ci={itemKey}
			className={cx("inline-flex shrink-0 items-center", toneText[look.tone], className)}
		>
			<Icon name={look.icon} className={glyph} />
			<span aria-hidden="true">{ci.short}</span>
			<span className={hidden}>{ci.label}</span>
		</span>
	);
}

/** A pull request: two-tone, the label, then the state in words on its tint, then CI with its count. */
function Split({ tag: { kind, kindLabel, state, ci }, itemKey, children }: BodyProps) {
	const part = "gap-1 border-line border-l px-1.5 font-medium";
	return (
		<>
			<span className="inline-flex min-w-0 items-center gap-1 px-1.5 text-ink">
				<span title={kindLabel} className="inline-flex shrink-0 text-ink-muted">
					<Icon name={kindIcons[kind]} className={glyph} />
				</span>
				<span className={hidden}>{kindLabel}</span>
				<span className={labelClass}>{children}</span>
			</span>
			{state && (
				<span
					data-reference-state={itemKey}
					className={cx(
						"inline-flex shrink-0 items-center",
						part,
						toneSoft[state.tone],
						toneText[state.tone],
					)}
				>
					{state.icon && <Icon name={state.icon} className={glyph} />}
					{state.label}
				</span>
			)}
			{ci && (
				<CIMark ci={ci} itemKey={itemKey} className={cx(part, toneSoft[ciLooks[ci.status].tone])} />
			)}
		</>
	);
}

/**
 * An issue: a stub with a stripe in the state's colour, its glyph (the circle dot, the check once closed), the label and
 * the state in words.
 */
function Rail({ tag: { kind, kindLabel, state, ci }, itemKey, children }: BodyProps) {
	return (
		<>
			<span
				title={kindLabel}
				className={cx("inline-flex shrink-0", state ? toneText[state.tone] : "text-ink-muted")}
			>
				<Icon name={state?.icon ?? kindIcons[kind]} className={glyph} />
			</span>
			<span className={hidden}>{kindLabel}</span>
			<span className={cx(labelClass, "text-ink")}>{children}</span>
			{state && (
				<span
					data-reference-state={itemKey}
					className={cx("shrink-0 font-medium", toneText[state.tone])}
				>
					{state.label}
				</span>
			)}
			{ci && <CIMark ci={ci} itemKey={itemKey} className="gap-0.5 font-medium" />}
		</>
	);
}

/** One pull request or issue as one tag: its kind, its label (the link), its state and, for a pull request, its CI. */
export function ReferenceTag({ tag, itemKey, children, className }: ReferenceTagProps) {
	const split = tag.kind === "pull";
	return (
		<span
			data-reference-tag={split ? "split" : "rail"}
			data-reference-tag-state={tag.state ? tag.state.label : undefined}
			className={cx(
				// `relative`: the hidden labels (`sr-only`) are laid out inside the tag, not against the page (#754).
				"relative inline-flex max-w-full items-center whitespace-nowrap align-middle text-xs leading-5",
				split
					? "items-stretch overflow-hidden rounded-control border border-line bg-surface"
					: cx(
							"gap-1.5 rounded-r-control rounded-l-[2px] border border-line border-l-[3px] bg-surface-sunken py-px pr-1.5 pl-1",
							tag.state ? toneRail[tag.state.tone] : "border-l-line",
						),
				className,
			)}
		>
			{split ? (
				<Split tag={tag} itemKey={itemKey}>
					{children}
				</Split>
			) : (
				<Rail tag={tag} itemKey={itemKey}>
					{children}
				</Rail>
			)}
		</span>
	);
}
