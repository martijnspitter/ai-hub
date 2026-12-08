// The one icon set: Lucide (ISC), 24px outline glyphs at a 1.75 stroke, drawn at 16px. Only the icons listed here are
// bundled; add one by importing it here and naming it, never import `lucide-react` anywhere else.
import {
	Activity,
	ArrowLeft,
	Bell,
	BellOff,
	BellRing,
	Check,
	ChevronDown,
	ChevronRight,
	ChevronsUpDown,
	Copy,
	Download,
	Ellipsis,
	GitBranch,
	Hexagon,
	ImageDown,
	Inbox,
	LayoutGrid,
	Maximize2,
	Menu,
	Minus,
<<<<<<< HEAD
	Scan,
=======
	PanelLeftClose,
	PanelLeftOpen,
	PanelRightClose,
	PanelRightOpen,
>>>>>>> origin/main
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
	chevronDown: ChevronDown,
	chevronRight: ChevronRight,
	back: ArrowLeft,
	react: SmilePlus,
	bell: Bell,
	bellOff: BellOff,
	bellRing: BellRing,
	repo: GitBranch,
<<<<<<< HEAD
	expand: Maximize2,
	fit: Scan,
	zoomIn: ZoomIn,
	zoomOut: ZoomOut,
	copy: Copy,
	download: Download,
	downloadImage: ImageDown,
=======
	panelLeftClose: PanelLeftClose,
	panelLeftOpen: PanelLeftOpen,
	panelRightClose: PanelRightClose,
	panelRightOpen: PanelRightOpen,
>>>>>>> origin/main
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
