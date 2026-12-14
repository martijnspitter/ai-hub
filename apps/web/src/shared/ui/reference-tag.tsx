// The reference tag (#729): one tag per pull request or issue, with its state and its CI inside it, and unlike every
// other tag (`Badge`). Design step: three variants for the owner to pick from, shown in the workshop; the one picked
// replaces `ReferenceStatePill`'s two badges and the Overview row's two. Colour is never the only signal: every state
// and CI result has its own glyph, a title (hover) and words for assistive technology. No copy inside: the caller
// passes every word.
import type { ReactNode } from "react";
import { cx } from "../lib/cx";
import type { BadgeTone } from "./badge";
import { Icon, type IconName } from "./icon";

/** What the tag points at: a GitHub pull request or issue, a Linear issue, or a GitHub item of unknown kind. */
export type ReferenceTagKind = "pull" | "issue" | "linear" | "either";

/**
 * `chip`: compact, the state is the glyph (its shape and colour), CI a mark at the end; words on hover only.
 * `split`: two-tone, the label then the state in words on its tint, then CI with its count.
 * `rail`: a stub with a stripe in the state's colour, the state in words, CI as a mark with its count.
 */
export type ReferenceTagVariant = "chip" | "split" | "rail";

export interface ReferenceTagState {
	/** "Merged", "In progress": the provider's word, translated where it is ours. */
	readonly label: string;
	readonly tone: BadgeTone;
	/** The state's glyph: its shape says the state without colour (a merge, a crossed pull request, a check…). */
	readonly icon: IconName;
}

type ReferenceTagCIStatus = "passed" | "failed" | "running";

export interface ReferenceTagCI {
	readonly status: ReferenceTagCIStatus;
	/** The whole result in words, for hover and assistive technology: "CI failed · 2 of 5". */
	readonly label: string;
	/** What fits in the tag: "CI", "2/5". */
	readonly short: string;
}

const kindIcons: Record<ReferenceTagKind, IconName> = {
	pull: "pullRequest",
	issue: "issue",
	linear: "linearIssue",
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
	readonly variant: ReferenceTagVariant;
	readonly kind: ReferenceTagKind;
	/** "Pull request", "Linear issue": said before the label to assistive technology, and the kind glyph's title. */
	readonly kindLabel: string;
	/** Absent while the state is unknown: the tag without its state part. */
	readonly state?: ReferenceTagState | null;
	/** A pull request's checks; absent when the hub knows of none. */
	readonly ci?: ReferenceTagCI | null;
	/** The label: the link (`ReferenceLink`) or its text. */
	readonly children: ReactNode;
	readonly className?: string;
}

const hidden = "sr-only";
const glyph = "size-3.5";
const labelClass = "min-w-0 truncate font-mono";

/** The CI part: its mark, and its count where the variant shows one. */
function CIMark({
	ci,
	count,
	className,
}: {
	ci: ReferenceTagCI;
	count: boolean;
	className?: string;
}) {
	const look = ciLooks[ci.status];
	return (
		<span
			title={ci.label}
			data-reference-tag-ci={ci.status}
			className={cx("inline-flex shrink-0 items-center", toneText[look.tone], className)}
		>
			<Icon name={look.icon} className={glyph} />
			{count && <span aria-hidden="true">{ci.short}</span>}
			<span className={hidden}>{ci.label}</span>
		</span>
	);
}

function Chip({ kind, kindLabel, state, ci, children }: ReferenceTagProps) {
	return (
		<>
			<span
				title={state?.label ?? kindLabel}
				className={cx("inline-flex shrink-0", state ? toneText[state.tone] : "text-ink-muted")}
			>
				<Icon name={state?.icon ?? kindIcons[kind]} className={glyph} />
			</span>
			<span className={hidden}>{kindLabel}</span>
			<span className={cx(labelClass, "text-ink")}>{children}</span>
			{state && <span className={hidden}>{state.label}</span>}
			{ci && <CIMark ci={ci} count={false} className="border-line border-l pl-1" />}
		</>
	);
}

function Split({ kind, kindLabel, state, ci, children }: ReferenceTagProps) {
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
					className={cx(
						"inline-flex shrink-0 items-center",
						part,
						toneSoft[state.tone],
						toneText[state.tone],
					)}
				>
					<Icon name={state.icon} className={glyph} />
					{state.label}
				</span>
			)}
			{ci && <CIMark ci={ci} count className={cx(part, toneSoft[ciLooks[ci.status].tone])} />}
		</>
	);
}

function Rail({ kind, kindLabel, state, ci, children }: ReferenceTagProps) {
	return (
		<>
			<span
				title={kindLabel}
				className={cx("inline-flex shrink-0", state ? toneText[state.tone] : "text-ink-muted")}
			>
				<Icon name={kindIcons[kind]} className={glyph} />
			</span>
			<span className={hidden}>{kindLabel}</span>
			<span className={cx(labelClass, "text-ink")}>{children}</span>
			{state && (
				<span className={cx("shrink-0 font-medium", toneText[state.tone])}>{state.label}</span>
			)}
			{ci && <CIMark ci={ci} count className="gap-0.5 font-medium" />}
		</>
	);
}

const frames: Record<ReferenceTagVariant, (state: ReferenceTagState | null | undefined) => string> =
	{
		chip: () => "gap-1 rounded-full border border-line bg-surface py-px pr-2 pl-1.5",
		split: () => "items-stretch overflow-hidden rounded-control border border-line bg-surface",
		rail: (state) =>
			cx(
				"gap-1.5 rounded-r-control rounded-l-[2px] border border-line border-l-[3px] bg-surface-sunken py-px pr-1.5 pl-1",
				state ? toneRail[state.tone] : "border-l-line",
			),
	};

const bodies: Record<ReferenceTagVariant, (props: ReferenceTagProps) => ReactNode> = {
	chip: Chip,
	split: Split,
	rail: Rail,
};

/** One pull request or issue as one tag: its kind, its label (the link), its state and, for a pull request, its CI. */
export function ReferenceTag(props: ReferenceTagProps) {
	const Body = bodies[props.variant];
	return (
		<span
			data-reference-tag={props.variant}
			data-reference-tag-state={props.state ? props.state.label : undefined}
			className={cx(
				"inline-flex max-w-full items-center whitespace-nowrap align-middle text-xs leading-5",
				frames[props.variant](props.state),
				props.className,
			)}
		>
			<Body {...props} />
		</span>
	);
}
