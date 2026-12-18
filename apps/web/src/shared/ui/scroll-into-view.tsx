import { type ComponentProps, type ReactNode, useEffect, useRef } from "react";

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

/**
 * Scrolls itself to the top of its scroll area when `active` becomes true (and when it appears active): the file or hunk
 * a diff's keys lead to. `className` can leave room for a sticky header (`scroll-mt-10`).
 */
export function ScrollIntoViewWhen({
	active,
	children,
	...props
}: { readonly active: boolean } & ComponentProps<"div">) {
	const ref = useRef<HTMLDivElement>(null);
	useEffect(() => {
		if (active) {
			ref.current?.scrollIntoView?.({ block: "start" });
		}
	}, [active]);
	return (
		<div ref={ref} {...props}>
			{children}
		</div>
	);
}
