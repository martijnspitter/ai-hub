import { type ReactNode, useEffect, useRef } from "react";

/**
 * Scrolls itself into view when it appears, the least that shows it (`nearest`): for a problem that shows up below the
 * fold of a scrolling dialog. It doesn't move focus.
 */
export function ScrollIntoView({ children }: { readonly children: ReactNode }) {
	const ref = useRef<HTMLDivElement>(null);
	useEffect(() => {
		ref.current?.scrollIntoView?.({ block: "nearest" });
	}, []);
	return <div ref={ref}>{children}</div>;
}
