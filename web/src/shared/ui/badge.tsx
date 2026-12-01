import type { ComponentProps } from "react";
import { cx } from "../lib/cx";

export type BadgeTone = "neutral" | "accent" | "success" | "warning" | "danger";

const tones: Record<BadgeTone, string> = {
	neutral: "bg-surface-sunken text-ink-muted",
	accent: "bg-accent-soft text-accent-strong",
	success: "bg-success-soft text-success",
	warning: "bg-warning-soft text-warning",
	danger: "bg-danger-soft text-danger",
};

export interface BadgeProps extends ComponentProps<"span"> {
	tone?: BadgeTone;
}

export function Badge({ tone = "neutral", className, ...props }: BadgeProps) {
	return (
		<span
			className={cx(
				"inline-flex items-center gap-1 rounded-full px-2 py-0.5 font-medium text-xs",
				tones[tone],
				className,
			)}
			{...props}
		/>
	);
}
