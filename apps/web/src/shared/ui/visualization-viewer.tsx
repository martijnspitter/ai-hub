// The full-screen viewer of a diagram or chart (#551): the same SVG as in the message (drawn again by the same code,
// ADR-0026, so Mermaid's strict mode and the inline-only Vega-Lite rules apply), fitted to the screen, zoomed and panned
// by changing its `viewBox`. Wheel, pinch, drag, `+` `-` `0` `1` and the arrows; no page zoom, no re-render.
import { Dialog as BaseDialog } from "@base-ui/react/dialog";
import {
	type PointerEvent,
	type ReactElement,
	type ReactNode,
	useEffect,
	useRef,
	useState,
} from "react";
import { cx } from "../lib/cx";
import {
	actualBox,
	type Box,
	fitBox,
	type Point,
	panBy,
	resizeBox,
	type Size,
	scaleOf,
	viewBoxAttribute,
	wheelFactor,
	zoomAt,
	zoomPercent,
	zoomStep,
	zoomToCenter,
} from "../lib/pan-zoom";
import type { VisualizationKind } from "../lib/visualizations";
import { Icon, type IconName } from "./icon";
import { Tooltip } from "./tooltip";
import { useVisualizationDrawing } from "./use-visualization-drawing";

/** Translated copy of the viewer; shared never translates itself. */
export interface VisualizationViewerLabels {
	/** The title of the dialog, by kind: "Diagram", "Chart". */
	readonly title: (kind: VisualizationKind) => string;
	readonly close: string;
	/** The zoom and pan area, announced to assistive technology, with the keys that work in it. */
	readonly area: string;
	readonly zoomIn: string;
	readonly zoomOut: string;
	readonly fit: string;
	readonly actualSize: string;
	/** The percentage's name: "Zoom". */
	readonly zoom: string;
	/** The zoom as shown: "125%". */
	readonly zoomLevel: (percent: number) => string;
	/** What the actual-size button shows: "1:1". */
	readonly actualSizeMark: string;
	readonly copySource: string;
	readonly sourceCopied: string;
	readonly downloadSvg: string;
	readonly downloadPng: string;
	readonly diagramFailed: (reason: string) => string;
	readonly chartFailed: string;
	readonly chartRefused: string;
}

/** What the viewer hands over to be saved: the SVG as drawn now, its size, and the colour behind it (for a PNG). */
export interface VisualizationDownload {
	readonly format: "svg" | "png";
	readonly name: string;
	readonly svg: string;
	readonly width: number;
	readonly height: number;
	readonly background: string;
}

export interface VisualizationViewerProps {
	/** The control that opens it (a `Button`); omit when `open` is controlled. */
	readonly trigger?: ReactElement;
	readonly open?: boolean;
	readonly onOpenChange?: (open: boolean) => void;
	readonly kind: VisualizationKind;
	readonly source: string;
	readonly labels: VisualizationViewerLabels;
	/** Puts the source on the clipboard (an action in the app); true when it worked. */
	readonly onCopy: (source: string) => Promise<boolean>;
	readonly onDownload: (download: VisualizationDownload) => void;
}

/** How far (px) an arrow key moves the drawing, and a shifted one. */
const arrowStep = 80;
const copiedForMs = 2000;

function sameBox(a: Box | null, b: Box): boolean {
	return a !== null && a.x === b.x && a.y === b.y && a.width === b.width && a.height === b.height;
}

/** The drawing's own area: its `viewBox`, else its size attributes. */
function homeOf(svg: SVGSVGElement): Box | null {
	const { x, y, width, height } = svg.viewBox.baseVal;
	if (width > 0 && height > 0) {
		return { x, y, width, height };
	}
	const w = Number.parseFloat(svg.getAttribute("width") ?? "");
	const h = Number.parseFloat(svg.getAttribute("height") ?? "");
	return w > 0 && h > 0 ? { x: 0, y: 0, width: w, height: h } : null;
}

/** Lets the SVG fill its area; its `viewBox` is ours from here on. */
function prepare(svg: SVGSVGElement, home: Box): void {
	svg.removeAttribute("style");
	svg.setAttribute("width", "100%");
	svg.setAttribute("height", "100%");
	svg.setAttribute("viewBox", viewBoxAttribute(home));
	svg.setAttribute("preserveAspectRatio", "xMidYMid meet");
	svg.style.display = "block";
}

/** The SVG as a standalone file: the whole drawing at its own size, whatever the viewer shows now. */
function exportable(svg: SVGSVGElement, home: Box): string {
	const copy = svg.cloneNode(true) as SVGSVGElement;
	copy.setAttribute("xmlns", "http://www.w3.org/2000/svg");
	copy.setAttribute("viewBox", viewBoxAttribute(home));
	copy.setAttribute("width", String(home.width));
	copy.setAttribute("height", String(home.height));
	copy.removeAttribute("style");
	return new XMLSerializer().serializeToString(copy);
}

function distance(a: Point, b: Point): number {
	return Math.hypot(a.x - b.x, a.y - b.y);
}

function middle(a: Point, b: Point): Point {
	return { x: (a.x + b.x) / 2, y: (a.y + b.y) / 2 };
}

const toolButton =
	"flex size-9 shrink-0 items-center justify-center rounded-control text-ink-muted hover:bg-hover hover:text-ink focus-visible:outline-2 focus-visible:outline-focus max-md:size-11";

function ToolButton({
	label,
	icon,
	onClick,
	children,
}: {
	readonly label: string;
	readonly icon?: IconName;
	readonly onClick: () => void;
	readonly children?: ReactNode;
}) {
	return (
		<Tooltip label={label}>
			<button type="button" aria-label={label} onClick={onClick} className={toolButton}>
				{icon ? <Icon name={icon} /> : children}
			</button>
		</Tooltip>
	);
}

function Viewport({
	kind,
	source,
	labels,
	onCopy,
	onDownload,
}: Omit<VisualizationViewerProps, "trigger" | "open" | "onOpenChange">) {
	const root = useRef<HTMLDivElement>(null);
	const stage = useRef<HTMLDivElement>(null);
	const drawing = useRef<HTMLDivElement>(null);
	const { state, reason, drawn } = useVisualizationDrawing(drawing, kind, source);
	const [home, setHome] = useState<Box | null>(null);
	const [screen, setScreen] = useState<Size | null>(null);
	const [box, setBox] = useState<Box | null>(null);
	const [copied, setCopied] = useState(false);
	// Until the person zooms or pans, a resize keeps the drawing fitted.
	const fitted = useRef(true);
	const previousScreen = useRef<Size | null>(null);
	const pointers = useRef(new Map<number, Point>());
	// The latest of what event listeners (added once) read.
	const latest = useRef({ home, screen });
	latest.current = { home, screen };

	// The drawing, once drawn (and again after a redraw: a new theme replaces the SVG).
	// biome-ignore lint/correctness/useExhaustiveDependencies: `drawn` counts the draws; each one has a new SVG to prepare
	useEffect(() => {
		const svg = drawing.current?.querySelector("svg");
		const found = svg ? homeOf(svg) : null;
		if (svg && found) {
			prepare(svg, found);
			setHome((previous) => (sameBox(previous, found) ? previous : found));
		}
	}, [drawn]);

	// The size of the area the drawing is shown in.
	useEffect(() => {
		const element = stage.current;
		if (!element) {
			return;
		}
		const measure = () => {
			if (element.clientWidth > 0 && element.clientHeight > 0) {
				setScreen({ width: element.clientWidth, height: element.clientHeight });
			}
		};
		measure();
		const observer = new ResizeObserver(measure);
		observer.observe(element);
		return () => observer.disconnect();
	}, []);

	// Fit on open and while untouched; otherwise keep what the person is looking at.
	useEffect(() => {
		if (!home || !screen) {
			return;
		}
		const before = previousScreen.current;
		previousScreen.current = screen;
		setBox((current) =>
			current === null || fitted.current || before === null
				? fitBox(home, screen)
				: resizeBox(current, before, screen),
		);
	}, [home, screen]);

	// biome-ignore lint/correctness/useExhaustiveDependencies: a redraw (`drawn`) has a new SVG that needs the box
	useEffect(() => {
		const svg = drawing.current?.querySelector("svg");
		if (svg && box) {
			svg.setAttribute("viewBox", viewBoxAttribute(box));
		}
	}, [box, drawn]);

	useEffect(() => {
		if (!copied) {
			return;
		}
		const timer = window.setTimeout(() => setCopied(false), copiedForMs);
		return () => window.clearTimeout(timer);
	}, [copied]);

	const change = (next: (box: Box, screen: Size, home: Box) => Box) => {
		const { home: area, screen: size } = latest.current;
		if (!area || !size) {
			return;
		}
		fitted.current = false;
		setBox((current) => (current ? next(current, size, area) : current));
	};
	const fit = () => {
		const { home: area, screen: size } = latest.current;
		if (area && size) {
			fitted.current = true;
			setBox(fitBox(area, size));
		}
	};
	const actual = () => change((current, size) => actualBox(current, size));
	const zoomBy = (factor: number) =>
		change((current, size, area) => zoomToCenter(current, size, area, factor));

	// The listeners below are added once; they call the latest of these.
	const controls = useRef({ change, fit, actual, zoomBy });
	controls.current = { change, fit, actual, zoomBy };

	// The wheel zooms around the pointer. It must not scroll or zoom the page, which a passive listener can't stop.
	useEffect(() => {
		const element = stage.current;
		if (!element) {
			return;
		}
		const onWheel = (event: WheelEvent) => {
			event.preventDefault();
			const rect = element.getBoundingClientRect();
			const point = { x: event.clientX - rect.left, y: event.clientY - rect.top };
			const factor = wheelFactor(event.deltaY, event.deltaMode, event.ctrlKey);
			controls.current.change((current, size, area) => zoomAt(current, size, area, factor, point));
		};
		element.addEventListener("wheel", onWheel, { passive: false });
		return () => element.removeEventListener("wheel", onWheel);
	}, []);

	// `+` `-` `0` `1` and the arrows: keys of the viewer, handled before the page's own keys see them.
	useEffect(() => {
		const element = root.current;
		if (!element) {
			return;
		}
		const onKeyDown = (event: KeyboardEvent) => {
			if (event.ctrlKey || event.metaKey || event.altKey) {
				return;
			}
			const move = event.shiftKey ? arrowStep * 4 : arrowStep;
			const pan: Record<string, [number, number]> = {
				ArrowLeft: [move, 0],
				ArrowRight: [-move, 0],
				ArrowUp: [0, move],
				ArrowDown: [0, -move],
			};
			const target = pan[event.key];
			if (event.key === "+" || event.key === "=") {
				controls.current.zoomBy(zoomStep);
			} else if (event.key === "-" || event.key === "_") {
				controls.current.zoomBy(1 / zoomStep);
			} else if (event.key === "0") {
				controls.current.fit();
			} else if (event.key === "1") {
				controls.current.actual();
			} else if (target) {
				controls.current.change((current, size, area) =>
					panBy(current, size, area, target[0], target[1]),
				);
			} else {
				return;
			}
			event.preventDefault();
			event.stopPropagation();
		};
		element.addEventListener("keydown", onKeyDown);
		return () => element.removeEventListener("keydown", onKeyDown);
	}, []);

	const localPoint = (event: PointerEvent<HTMLElement>): Point => {
		const rect = event.currentTarget.getBoundingClientRect();
		return { x: event.clientX - rect.left, y: event.clientY - rect.top };
	};
	const onPointerDown = (event: PointerEvent<HTMLElement>) => {
		event.currentTarget.setPointerCapture(event.pointerId);
		pointers.current.set(event.pointerId, localPoint(event));
	};
	const onPointerMove = (event: PointerEvent<HTMLElement>) => {
		const previous = pointers.current.get(event.pointerId);
		if (!previous) {
			return;
		}
		const now = localPoint(event);
		const others = [...pointers.current.entries()].filter(([id]) => id !== event.pointerId);
		const other = others[0]?.[1];
		pointers.current.set(event.pointerId, now);
		if (!other) {
			change((current, size, area) =>
				panBy(current, size, area, now.x - previous.x, now.y - previous.y),
			);
			return;
		}
		// Two fingers: the distance between them zooms, their middle pans.
		const before = distance(previous, other);
		const factor = before > 0 ? distance(now, other) / before : 1;
		const from = middle(previous, other);
		const to = middle(now, other);
		change((current, size, area) =>
			panBy(zoomAt(current, size, area, factor, to), size, area, to.x - from.x, to.y - from.y),
		);
	};
	const onPointerEnd = (event: PointerEvent<HTMLElement>) => {
		pointers.current.delete(event.pointerId);
	};

	const copy = () => void onCopy(source).then((ok) => setCopied(ok));
	const download = (format: "svg" | "png") => {
		const svg = drawing.current?.querySelector("svg");
		if (svg && home && stage.current) {
			onDownload({
				format,
				name: kind,
				svg: exportable(svg, home),
				width: home.width,
				height: home.height,
				background: getComputedStyle(stage.current).backgroundColor,
			});
		}
	};

	const failure =
		state === "refused"
			? labels.chartRefused
			: state === "failed"
				? kind === "mermaid"
					? labels.diagramFailed(reason)
					: labels.chartFailed
				: null;
	const percent = box && screen ? zoomPercent(scaleOf(box, screen)) : null;
	const ready = state === "drawn" && box !== null;

	return (
		<div ref={root} className="flex min-h-0 flex-1 flex-col">
			<div className="flex flex-wrap items-center gap-1 border-line border-b px-3 py-1.5">
				<BaseDialog.Title className="mr-auto font-semibold text-base">
					{labels.title(kind)}
				</BaseDialog.Title>
				<ToolButton label={labels.zoomOut} icon="zoomOut" onClick={() => zoomBy(1 / zoomStep)} />
				<output
					aria-label={labels.zoom}
					data-zoom={percent ?? undefined}
					className="min-w-12 text-center text-ink-muted text-sm tabular-nums"
				>
					{percent === null ? null : labels.zoomLevel(percent)}
				</output>
				<ToolButton label={labels.zoomIn} icon="zoomIn" onClick={() => zoomBy(zoomStep)} />
				<ToolButton label={labels.fit} icon="fit" onClick={fit} />
				<ToolButton label={labels.actualSize} onClick={actual}>
					<span aria-hidden="true" className="font-medium text-xs">
						{labels.actualSizeMark}
					</span>
				</ToolButton>
				<span aria-hidden="true" className="mx-1 h-5 w-px bg-line" />
				<ToolButton
					label={copied ? labels.sourceCopied : labels.copySource}
					icon={copied ? "check" : "copy"}
					onClick={copy}
				/>
				<ToolButton label={labels.downloadSvg} icon="download" onClick={() => download("svg")} />
				<ToolButton
					label={labels.downloadPng}
					icon="downloadImage"
					onClick={() => download("png")}
				/>
				<BaseDialog.Close aria-label={labels.close} className={cx(toolButton, "ml-1")}>
					<Icon name="close" />
				</BaseDialog.Close>
			</div>
			<div
				ref={stage}
				role="application"
				aria-label={labels.area}
				// biome-ignore lint/a11y/noNoninteractiveTabindex: a canvas-like widget with its own keys (zoom, pan); it takes focus so they work
				tabIndex={0}
				data-viewer-area
				data-ready={ready}
				onPointerDown={onPointerDown}
				onPointerMove={onPointerMove}
				onPointerUp={onPointerEnd}
				onPointerCancel={onPointerEnd}
				className="relative min-h-0 flex-1 cursor-grab touch-none overflow-hidden bg-surface-sunken outline-none focus-visible:outline-2 focus-visible:outline-focus focus-visible:-outline-offset-2 active:cursor-grabbing"
			>
				{/* Drawn into here; the SVG fills it, and the box says which part of the drawing shows. */}
				<div
					ref={drawing}
					data-visualization={kind}
					data-state={state}
					className="absolute inset-0 select-none [&_svg]:size-full [&>div]:size-full"
				/>
				{failure && <p className="absolute top-3 left-3 text-danger text-sm">{failure}</p>}
			</div>
		</div>
	);
}

/** A diagram or chart over the whole viewport, with zoom and pan. The caller owns whether it is open (an action). */
export function VisualizationViewer({
	trigger,
	open,
	onOpenChange,
	...viewport
}: VisualizationViewerProps) {
	return (
		<BaseDialog.Root
			{...(open !== undefined ? { open } : {})}
			{...(onOpenChange ? { onOpenChange } : {})}
		>
			{trigger && <BaseDialog.Trigger render={trigger} />}
			<BaseDialog.Portal>
				<BaseDialog.Backdrop className="fixed inset-0 bg-scrim transition-opacity data-[ending-style]:opacity-0 data-[starting-style]:opacity-0" />
				<BaseDialog.Popup
					data-visualization-viewer
					initialFocus={() => document.querySelector<HTMLElement>("[data-viewer-area]")}
					className="fixed inset-0 flex flex-col bg-surface text-ink shadow-overlay outline-none transition-opacity duration-[var(--duration-slow)] data-[ending-style]:opacity-0 data-[starting-style]:opacity-0"
				>
					<Viewport {...viewport} />
				</BaseDialog.Popup>
			</BaseDialog.Portal>
		</BaseDialog.Root>
	);
}
