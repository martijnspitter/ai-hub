import type { ComponentProps } from "react";
import { cx } from "../lib/cx";

export function Card({ className, ...props }: ComponentProps<"section">) {
	return (
		<section
			className={cx("rounded-panel border border-line bg-surface p-4 shadow-panel", className)}
			{...props}
		/>
	);
}
