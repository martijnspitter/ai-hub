import { Slot } from "@radix-ui/react-slot";
import type { ComponentProps } from "react";
import { cx } from "../lib/cx";

export type ButtonVariant = "primary" | "secondary" | "ghost";

const variants: Record<ButtonVariant, string> = {
	primary: "bg-accent text-accent-ink hover:bg-accent-strong",
	secondary: "border border-line bg-surface text-ink hover:bg-surface-sunken",
	ghost: "text-ink-muted hover:bg-surface-sunken hover:text-ink",
};

export interface ButtonProps extends ComponentProps<"button"> {
	variant?: ButtonVariant;
	/** Render the child element (e.g. a router link) with button styling instead of a `<button>`. */
	asChild?: boolean;
}

export function Button({
	variant = "secondary",
	asChild = false,
	className,
	type,
	...props
}: ButtonProps) {
	const Component = asChild ? Slot : "button";
	return (
		<Component
			className={cx(
				"inline-flex items-center justify-center gap-2 rounded-control px-3 py-1.5 font-medium text-sm transition-colors",
				"focus-visible:outline-2 focus-visible:outline-focus focus-visible:outline-offset-2",
				"disabled:pointer-events-none disabled:opacity-50",
				variants[variant],
				className,
			)}
			{...(asChild ? {} : { type: type ?? "button" })}
			{...props}
		/>
	);
}
