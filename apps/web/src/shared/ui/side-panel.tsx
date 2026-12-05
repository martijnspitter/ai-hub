import type { ComponentProps } from "react";
import { cx } from "../lib/cx";

/**
 * The side panel (Quiet's details panel): 288px on the `panel` surface with a hairline on its left, sections with plain
 * headings. It is where later artifacts open (`?panel=` in the URL, docs/design/05); it never holds the only way to do something a key can't.
 */
export function SidePanel({
	className,
	sheet,
	...props
}: ComponentProps<"aside"> & {
	/** Below `xl` the panel is a sheet over the page (fixed at its right edge) instead of beside it. */
	readonly sheet?: boolean;
}) {
	return (
		<aside
			className={cx(
				"flex w-(--size-side-panel) shrink-0 flex-col gap-5 overflow-y-auto border-line border-l bg-panel p-4",
				sheet && "max-xl:fixed max-xl:inset-y-0 max-xl:right-0 max-xl:z-20 max-xl:shadow-lg",
				className,
			)}
			{...props}
		/>
	);
}

export interface SidePanelSectionProps extends Omit<ComponentProps<"section">, "title"> {
	readonly title: string;
}

/** One section of a side panel: a plain heading and its content. */
export function SidePanelSection({ title, className, children, ...props }: SidePanelSectionProps) {
	return (
		<section className={cx("flex flex-col gap-2", className)} {...props}>
			<h3 className="font-medium text-ink-muted text-xs">{title}</h3>
			{children}
		</section>
	);
}
