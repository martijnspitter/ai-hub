// The one place an artifact (agent-written HTML) is rendered (ADR-0039, decision 4). Everything that keeps it harmless is
// here and nowhere else, and `lint/sandbox.test.ts` fails when another file draws an `<iframe>` or uses `srcdoc`:
//   - it is loaded from a URL (the hub's content endpoint, which answers with its own CSP), never `srcdoc`, never the
//     HTML in the app's DOM;
//   - `sandbox="allow-scripts"` and nothing else, in particular never `allow-same-origin`: an opaque origin, so the
//     design cannot reach the app's cookies, storage or API. No popups, forms, downloads, modals or top navigation either;
//   - `referrerpolicy="no-referrer"`, `allow=""` (no camera, microphone, …).
// CSP can't stop a frame from navigating *itself* elsewhere, so a second `load` of the frame is an escape: it is unloaded
// and `escapedLabel` is shown instead.
import { type CSSProperties, useEffect, useRef, useState } from "react";
import { cx } from "../lib/cx";

export interface SandboxedFrameProps {
	/** The artifact's content URL. */
	readonly src: string;
	/** What the frame is, for assistive technology ("B · Compact"). */
	readonly title: string;
	/** Shown in place of the frame once it tried to open another page ("This design tried to open another page…"). */
	readonly escapedLabel: string;
	readonly className?: string;
	/**
	 * A preview in a card: the design is laid out at `width`×`height` (its own viewport) and scaled to the width of the box,
	 * inert (`pointer-events: none`, out of the tab order) and mounted only while the box is on screen, so a thread with
	 * many designs stays cheap and nothing runs that nobody sees. Without it the frame is live and fills its box.
	 */
	readonly preview?: { readonly width: number; readonly height: number };
}

/** The frame itself: counts its loads and says when it loaded a second time. */
function RawFrame({
	src,
	title,
	className,
	style,
	inert,
	onEscape,
}: {
	src: string;
	title: string;
	className?: string;
	style?: CSSProperties;
	inert?: boolean;
	onEscape: () => void;
}) {
	const loads = useRef(0);
	return (
		<iframe
			src={src}
			title={title}
			sandbox="allow-scripts"
			referrerPolicy="no-referrer"
			allow=""
			loading="lazy"
			className={className}
			style={style}
			{...(inert ? { tabIndex: -1 } : {})}
			onLoad={() => {
				loads.current += 1;
				if (loads.current > 1) {
					onEscape();
				}
			}}
		/>
	);
}

function Escaped({ label, className }: { label: string; className?: string }) {
	return (
		<p
			role="status"
			data-sandbox="escaped"
			className={cx(
				"flex items-center justify-center bg-surface-sunken p-3 text-center text-ink-muted text-sm",
				className,
			)}
		>
			{label}
		</p>
	);
}

function LiveFrame({ src, title, escapedLabel, className }: SandboxedFrameProps) {
	const [escaped, setEscaped] = useState(false);
	if (escaped) {
		return <Escaped label={escapedLabel} className={cx("min-h-24", className)} />;
	}
	return (
		<RawFrame
			src={src}
			title={title}
			className={cx("block h-full w-full border-0 bg-[white]", className)}
			onEscape={() => setEscaped(true)}
		/>
	);
}

function PreviewFrame({
	src,
	title,
	escapedLabel,
	className,
	preview,
}: SandboxedFrameProps & {
	readonly preview: { readonly width: number; readonly height: number };
}) {
	const box = useRef<HTMLDivElement>(null);
	const [scale, setScale] = useState(0);
	const [visible, setVisible] = useState(false);
	const [escaped, setEscaped] = useState(false);

	useEffect(() => {
		const element = box.current;
		if (!element) {
			return;
		}
		const sizes = new ResizeObserver(([entry]) => {
			if (entry) {
				setScale(entry.contentRect.width / preview.width);
			}
		});
		const sight = new IntersectionObserver(
			([entry]) => setVisible(entry?.isIntersecting === true),
			{
				rootMargin: "120px",
			},
		);
		sizes.observe(element);
		sight.observe(element);
		return () => {
			sizes.disconnect();
			sight.disconnect();
		};
	}, [preview.width]);

	return (
		<div
			ref={box}
			data-sandbox="preview"
			className={cx("relative overflow-hidden bg-surface-sunken", className)}
			style={{ aspectRatio: `${preview.width} / ${preview.height}` }}
		>
			{escaped ? (
				<Escaped label={escapedLabel} className="absolute inset-0" />
			) : (
				visible &&
				scale > 0 && (
					<RawFrame
						src={src}
						title={title}
						inert
						className="pointer-events-none absolute top-0 left-0 block origin-top-left border-0 bg-[white]"
						style={{
							width: preview.width,
							height: preview.height,
							scale,
						}}
						onEscape={() => setEscaped(true)}
					/>
				)
			)}
		</div>
	);
}

/** An artifact's HTML in a sandboxed frame: live, or as an inert preview scaled into a card. */
export function SandboxedFrame(props: SandboxedFrameProps) {
	// Keyed by its URL: another artifact is a new frame with a fresh escape check.
	return props.preview ? (
		<PreviewFrame key={props.src} {...props} preview={props.preview} />
	) : (
		<LiveFrame key={props.src} {...props} />
	);
}
