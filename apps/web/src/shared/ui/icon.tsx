// The one icon set: Lucide (ISC), 24px outline glyphs at a 1.75 stroke, drawn at 16px. Only the icons listed here are
// bundled; add one by importing it here and naming it, never import `lucide-react` anywhere else.
import {
	Activity,
	Archive,
	ArrowLeft,
	Bell,
	BellOff,
	BellRing,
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
	Copy,
	Download,
	Ellipsis,
	GitBranch,
	GitMerge,
	GitPullRequest,
	GitPullRequestClosed,
	GitPullRequestDraft,
	Hexagon,
	ImageDown,
	Inbox,
	LayoutGrid,
	Link2,
	LoaderCircle,
	Maximize2,
	Menu,
	Minus,
	PanelLeftClose,
	PanelLeftOpen,
	PanelRightClose,
	PanelRightOpen,
	Ratio,
	Scan,
	Search,
	SmilePlus,
	Star,
	Users,
	X,
	ZoomIn,
	ZoomOut,
} from "lucide-react";
import { cx } from "../lib/cx";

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
