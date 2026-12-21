import { type ReactNode, useEffect, useRef, useState } from "react";

/**
 * A region of known height that draws its content only while it is near the scroll area it sits in (windowing, #443):
 * the placeholder keeps the height, so what is above never moves and a jump to a far region lands right. Drawn, the height
 * is a minimum: content may grow (a comment opened under a line, #444). `eager`
 * draws it from the first paint (the part the person is on); it is then windowed like any other.
 */
export function LazyRegion({
	height,
	eager = false,
	margin = 1200,
	children,
}: {
	/** The pixels the content takes, so the placeholder can stand for it. */
	readonly height: number;
	readonly eager?: boolean;
	/** How far (px) above and below the scroll area it still draws. */
	readonly margin?: number;
	readonly children: ReactNode;
}) {
	const ref = useRef<HTMLDivElement>(null);
	const [near, setNear] = useState(eager);
	useEffect(() => {
		const element = ref.current;
		if (!element || typeof IntersectionObserver === "undefined") {
			setNear(true);
			return;
		}
		const observer = new IntersectionObserver(
			(entries) => setNear(entries.at(-1)?.isIntersecting ?? false),
			{ root: element.closest("[data-scroll-viewport]"), rootMargin: `${margin}px 0px` },
		);
		observer.observe(element);
		return () => observer.disconnect();
	}, [margin]);
	return (
		<div
			ref={ref}
			style={near ? { minHeight: height } : { height }}
			data-lazy-region={near ? "drawn" : "reserved"}
		>
			{near ? children : null}
		</div>
	);
}
