// The one icon set: Lucide (ISC), 24px outline glyphs at a 1.75 stroke, drawn at 16px. Only the icons listed here are
// bundled; add one by importing it here and naming it, never import `lucide-react` anywhere else. The provider marks
// (`github`, `linear`, #754) are ours, drawn in the same style: neutral, outline, monochrome (`currentColor`), never a
// vendor's logo file.

import {
	Activity,
	Archive,
	ArrowLeft,
	Bell,
	BellOff,
	BellRing,
	Bold,
	Check,
	ChevronDown,
	ChevronLeft,
	ChevronRight,
	ChevronsUpDown,
	CircleAlert,
	CircleCheck,
	CircleDot,
	CirclePause,
	Clock,
	Code,
	Copy,
	CornerDownLeft,
	Download,
	Ellipsis,
	FileDiff,
	GitBranch,
	GitMerge,
	GitPullRequest,
	GitPullRequestClosed,
	GitPullRequestDraft,
	Hexagon,
	ImageDown,
	Inbox,
	Italic,
	LayoutGrid,
	Link2,
	List,
	ListOrdered,
	LoaderCircle,
	Maximize2,
	Menu,
	Minus,
	PanelLeftClose,
	PanelLeftOpen,
	PanelRightClose,
	PanelRightOpen,
	Plus,
	Quote,
	Ratio,
	Scan,
	Search,
	SmilePlus,
	SquareCode,
	Star,
	Strikethrough,
	Users,
	X,
	ZoomIn,
	ZoomOut,
} from "lucide-react";
import type { ReactNode, SVGProps } from "react";
import { cx } from "../lib/cx";

type MarkProps = Pick<SVGProps<SVGSVGElement>, "className" | "strokeWidth">;

/** A mark on the Lucide grid: 24px, round caps and joins, the stroke in the current colour; decorative, like every icon. */
function Mark({ children, ...props }: MarkProps & { children: ReactNode }) {
	return (
		<svg
			aria-hidden="true"
			xmlns="http://www.w3.org/2000/svg"
			viewBox="0 0 24 24"
			fill="none"
			stroke="currentColor"
			strokeLinecap="round"
			strokeLinejoin="round"
			{...props}
		>
			{children}
		</svg>
	);
}

/** GitHub, as a reference tag's provider (#754): a cat's head over a stem and its tail, our own outline. */
function GitHubMark(props: MarkProps) {
	return (
		<Mark {...props}>
			<path d="M12 15c-4.4 0-7-2-7-5.5 0-1.6.3-3.1 1-4.5 1.3.3 2.5 1 3.3 1.7a12 12 0 0 1 5.4 0C15.5 6 16.7 5.3 18 5c.7 1.4 1 2.9 1 4.5 0 3.5-2.6 5.5-7 5.5Z" />
			<path d="M10 15v6M14 15v6M10 18.5c-2.5.8-4 0-5-1.5" />
		</Mark>
	);
}

/** Linear, as a reference tag's provider (#754): a circle with two parallel strokes across its lower left, our own outline. */
function LinearMark(props: MarkProps) {
	return (
		<Mark {...props}>
			<circle cx="12" cy="12" r="9" />
			<path d="M3.9 8.1 15.9 20.1M3 11.5l9.5 9.5" />
		</Mark>
	);
}

const icons = {
	work: Activity,
	inbox: Inbox,
	menu: Menu,
	agent: Hexagon,
	teams: Users,
	overview: LayoutGrid,
	search: Search,
	check: Check,
	minus: Minus,
	plus: Plus,
	chevrons: ChevronsUpDown,
	more: Ellipsis,
	close: X,
	star: Star,
	running: LoaderCircle,
	waiting: Clock,
	blocked: CircleAlert,
	done: CircleCheck,
	idle: CirclePause,
	chevronDown: ChevronDown,
	chevronRight: ChevronRight,
	chevronLeft: ChevronLeft,
	back: ArrowLeft,
	archive: Archive,
	react: SmilePlus,
	bell: Bell,
	bellOff: BellOff,
	bellRing: BellRing,
	repo: GitBranch,
	pullRequest: GitPullRequest,
	pullRequestDraft: GitPullRequestDraft,
	pullRequestMerged: GitMerge,
	pullRequestClosed: GitPullRequestClosed,
	issue: CircleDot,
	link: Link2,
	expand: Maximize2,
	diff: FileDiff,
	fit: Scan,
	actualSize: Ratio,
	zoomIn: ZoomIn,
	zoomOut: ZoomOut,
	copy: Copy,
	download: Download,
	downloadImage: ImageDown,
	panelLeftClose: PanelLeftClose,
	panelLeftOpen: PanelLeftOpen,
	panelRightClose: PanelRightClose,
	panelRightOpen: PanelRightOpen,
	github: GitHubMark,
	linear: LinearMark,
	bold: Bold,
	italic: Italic,
	code: Code,
	strikethrough: Strikethrough,
	list: List,
	listOrdered: ListOrdered,
	quote: Quote,
	codeBlock: SquareCode,
	newParagraph: CornerDownLeft,
} as const;

export type IconName = keyof typeof icons;

export interface IconProps {
	readonly name: IconName;
	readonly className?: string;
}

/** A decorative icon (hidden from assistive technology): the text next to it is the label. */
export function Icon({ name, className }: IconProps) {
	const Glyph = icons[name];
	return (
		<Glyph aria-hidden="true" strokeWidth={1.75} className={cx("size-4 shrink-0", className)} />
	);
}
