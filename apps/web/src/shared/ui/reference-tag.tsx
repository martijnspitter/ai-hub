// The reference tag (#729): one tag per pull request or issue, with its state and its CI inside it, and unlike every
// other tag (`Badge`). The owner's pick (Dec 14): a pull request is a split tag (its label | its state | its CI), an issue
// (GitHub or Linear) a rail, a stub with a stripe in its state's colour, the circle-dot glyph (a check once closed, the
// owner's correction) and its state in words.
// The look follows the kind; callers don't choose it. Colour is never the only signal: the state is in words, a pull
// request's state has its own glyph, and CI has a glyph, a title (hover) and words for assistive technology. No copy
// inside: the caller passes every word.
// The label is short (#754): the provider's mark (GitHub, Linear) and `web-app#812`, `#826` or `ENG-1235`; the full name
// (`acme/web-app#812, pull request on GitHub`) is its tooltip and what assistive technology reads. Where it doesn't fit,
// the repo is cut, never the number.
// The title (#835) follows the label, on one line, cut with an ellipsis at `--reference-title-max` (about 24ch) and by
// the tag's own container: it gives way first, then the repo, never the number, the state or CI. It is the link's too,
// and its text is in the tooltip and the accessible name (`acme/web-app#812 Fix the login, pull request on GitHub`).
// A tag without a title (the hub doesn't know it, or it held a secret) is the tag as it was, with no gap.
// A pull request's tag can end in one more part, the action of the thread it is in (#445, "View diff"): the thread
// provides what it draws (`ReferenceTagActionProvider`), the tag only gives it its place and its rule.
// A commit (#850) is a split tag with no state and no CI: its label (`web-app@4e1c9d2`) and its first line once the hub
// knows it, then the same "View diff".
import { createContext, type FocusEvent, type PointerEvent, type ReactNode, use } from "react";
import { cx } from "../lib/cx";
import type { BadgeTone } from "./badge";
import { Icon, type IconName } from "./icon";

/** What the tag points at: a pull request, an issue (GitHub or Linear), a commit, or a GitHub item of unknown kind. */
export type ReferenceTagKind = "pull" | "issue" | "either" | "commit";

/** Where the item lives: its mark before the label. */
type ReferenceTagProvider = "github" | "linear";

/** What the tag shows as its label: `web-app` and `#812`, or no repo and `#826` or `ENG-1235`. */
interface ReferenceTagLabel {
	/** The repo without its owner (`web-app`), cut first where the tag doesn't fit; empty when the label has none. */
	readonly repo: string;
	/** `#812`, `@4e1c9d2`, `ENG-1235`: always shown in full. */
	readonly number: string;
}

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

/** Everything a tag shows: what the mappers give. */
export interface ReferenceTagViewModel {
	readonly kind: ReferenceTagKind;
	/** "Pull request", "Linear issue": the title of an issue's state glyph. */
	readonly kindLabel: string;
	readonly provider: ReferenceTagProvider;
	/** "GitHub", "Linear": the mark's title. */
	readonly providerLabel: string;
	readonly label: ReferenceTagLabel;
	/** "acme/web-app#812, pull request on GitHub": the label's tooltip and what assistive technology reads for it. */
	readonly name: string;
	/** The item's title (#835): drawn after the label, cut at a max width, whole in `name`; null while unknown or withheld. */
	readonly title: string | null;
	/** Null while the state is unknown: the tag without its state part. */
	readonly state: ReferenceTagState | null;
	/** A pull request's checks; null when the hub knows of none. */
	readonly ci: ReferenceTagCI | null;
}

const kindIcons: Record<ReferenceTagKind, IconName> = {
	pull: "pullRequest",
	issue: "issue",
	either: "link",
	commit: "link",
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

/** What "View diff" is for: a pull request (`acme/web-app#812`) or a commit (`acme/web-app@4e1c9d2`, #850), by its link. */
export interface ReferenceTagDiffTarget {
	readonly kind: "pull" | "commit";
	readonly link: string;
}

/** What a thread offers on its pull requests' and commits' tags (#445, #850): the part at the end of a tag, and which tag the keys apply to. */
interface ReferenceTagActions {
	/** What the thread draws at the end of the tag of the pull request or commit it is given. */
	readonly render: (target: ReferenceTagDiffTarget) => ReactNode;
	/** The tag under the pointer or with focus is the one `⌘K` offers the action for; `null` when none is. */
	readonly select: (target: ReferenceTagDiffTarget | null) => void;
}

const ReferenceTagActionContext = createContext<ReferenceTagActions | null>(null);

/** The pull request and commit tags below it end in what `actions.render` draws, and tell `actions.select` which one is current. */
export function ReferenceTagActionProvider({
	actions,
	children,
}: {
	actions: ReferenceTagActions;
	children: ReactNode;
}) {
	return <ReferenceTagActionContext value={actions}>{children}</ReferenceTagActionContext>;
}

/** Focus moved into a dialog the tag isn't in (the command centre opened over it): the tag is still the one its keys apply to. */
function movedIntoDialog(target: EventTarget | null, tag: Element): boolean {
	const dialog = target instanceof Element ? target.closest('[role="dialog"]') : null;
	return dialog !== null && !dialog.contains(tag);
}

export interface ReferenceTagProps {
	readonly tag: ReferenceTagViewModel;
	/** The item's key (`acme/web-app#12`, `linear:ENG-1234`): marks the state and CI parts for tests and styles. */
	readonly itemKey?: string | undefined;
	/** The link "View diff" is for (`acme/web-app#812`, `acme/web-app@4e1c9d2`): a pull request's or a commit's tag ends in the thread's action, when the thread offers one. */
	readonly diffLink?: string | undefined;
	/** Wraps the label in its link (`ReferenceLink`); without it the label is text. */
	readonly children?: ((label: ReactNode) => ReactNode) | undefined;
	readonly className?: string;
}

type BodyProps = Omit<ReferenceTagProps, "className" | "diffLink"> & {
	/** The thread's action for this pull request or commit, drawn last. */
	readonly action?: ReactNode;
};

const hidden = "sr-only";
const glyph = "size-3.5";

/**
 * The provider's mark, then the label: the repo, cut first, and the number, never cut. The link (when there is one)
 * holds the label only, so its accessible name is the full name; the visible short form is hidden from assistive
 * technology. The link becomes a flex box that may shrink (`*:`), or the repo could not be cut inside it.
 */
function Label({
	tag,
	separated,
	children,
}: {
	tag: ReferenceTagViewModel;
	/** A split tag sets its title off with a rule, as it does its state; a rail only with space. */
	separated: boolean;
	children: BodyProps["children"];
}) {
	const { label, name, title } = tag;
	const text = (
		<span title={name} data-reference-label="" className="flex min-w-0">
			{label.repo !== "" && (
				<span aria-hidden="true" data-reference-repo="" className="min-w-0 truncate">
					{label.repo}
				</span>
			)}
			<span aria-hidden="true" data-reference-number="" className="shrink-0">
				{label.number}
			</span>
			{title !== null && (
				// The title gives way first: it shrinks far faster than the repo, down to nothing. Its separator (a rule in a
				// split tag, space in a rail) is inside it, so it goes with it: nothing is left of a title with no room.
				<span
					aria-hidden="true"
					data-reference-title=""
					className={cx(
						"min-w-0 max-w-(--reference-title-max) shrink-[100000] truncate font-sans before:inline-block before:align-top",
						separated
							? "before:mr-1.5 before:ml-1.5 before:h-5 before:w-px before:bg-line"
							: "before:w-1.5",
					)}
				>
					{title}
				</span>
			)}
			<span className={hidden}>{name}</span>
		</span>
	);
	return (
		<span className="inline-flex min-w-0 items-center gap-1">
			<span
				title={tag.providerLabel}
				data-reference-provider={tag.provider}
				className="inline-flex shrink-0 text-ink-muted"
			>
				<Icon name={tag.provider} className={glyph} />
			</span>
			<span className="flex min-w-0 font-mono text-ink *:flex *:min-w-0">
				{children ? children(text) : text}
			</span>
		</span>
	);
}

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

/**
 * A pull request: two-tone, the mark, the label and its title, then the state in words on its tint, then CI with its
 * count. A commit has the first part only (and the action): no state, no CI.
 */
function Split({ tag, itemKey, children, action }: BodyProps) {
	const { state, ci } = tag;
	const part = "gap-1 border-line border-l px-1.5 font-medium";
	return (
		<>
			<span className="inline-flex min-w-0 items-center px-1.5">
				<Label tag={tag} separated>
					{children}
				</Label>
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
			{action}
		</>
	);
}

/**
 * An issue: a stub with a stripe in the state's colour, its glyph (the circle dot, the check once done), the mark and the
 * label, and the state in words.
 */
function Rail({ tag, itemKey, children }: BodyProps) {
	const { kind, kindLabel, state, ci } = tag;
	return (
		<>
			<span
				title={kindLabel}
				className={cx("inline-flex shrink-0", state ? toneText[state.tone] : "text-ink-muted")}
			>
				<Icon name={state?.icon ?? kindIcons[kind]} className={glyph} />
			</span>
			<Label tag={tag} separated={false}>
				{children}
			</Label>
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

/**
 * One pull request, issue or commit as one tag: its kind, its provider's mark and short label (inside the link `children` makes
 * of it), its state and, for a pull request, its CI.
 */
export function ReferenceTag({ tag, itemKey, diffLink, children, className }: ReferenceTagProps) {
	const split = tag.kind === "pull" || tag.kind === "commit";
	const actions = use(ReferenceTagActionContext);
	const target: ReferenceTagDiffTarget | null =
		split && diffLink !== undefined
			? { kind: tag.kind === "commit" ? "commit" : "pull", link: diffLink }
			: null;
	const offered = target !== null && actions !== null;
	const action = offered ? actions.render(target) : null;
	return (
		<span
			data-reference-tag={split ? "split" : "rail"}
			data-reference-tag-state={tag.state ? tag.state.label : undefined}
			{...(offered
				? {
						onPointerEnter: () => actions.select(target),
						onPointerLeave: (event: PointerEvent<HTMLElement>) => {
							if (!event.currentTarget.contains(document.activeElement)) {
								actions.select(null);
							}
						},
						onFocus: () => actions.select(target),
						onBlur: (event: FocusEvent<HTMLElement>) => {
							if (!movedIntoDialog(event.relatedTarget, event.currentTarget)) {
								actions.select(null);
							}
						},
					}
				: {})}
			className={cx(
				// `relative`: the hidden labels (`sr-only`) are laid out inside the tag, not against the page (#754).
				"relative inline-flex max-w-full items-center whitespace-nowrap align-middle text-xs leading-5",
				split
					? cx(
							"items-stretch rounded-control border border-line bg-surface",
							// The action's 44px touch target reaches beyond the tag's edge, so there it is not clipped.
							action === null ? "overflow-hidden" : "overflow-hidden max-md:overflow-visible",
						)
					: cx(
							"gap-1.5 rounded-r-control rounded-l-[2px] border border-line border-l-[3px] bg-surface-sunken py-px pr-1.5 pl-1",
							tag.state ? toneRail[tag.state.tone] : "border-l-line",
						),
				className,
			)}
		>
			{split ? (
				<Split tag={tag} itemKey={itemKey} action={action}>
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
