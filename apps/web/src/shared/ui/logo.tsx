import { cx } from "../lib/cx";

export interface LogoProps {
	/** The product name, translated by the caller (`app.name`): shared never imports core. */
	readonly name: string;
	/** mark: the symbol alone; wordmark: the symbol and the name beside it. */
	readonly variant?: "mark" | "wordmark";
	readonly className?: string;
}

/**
 * The AI Hub mark, D · Seat (#247): a hexagonal ring (the agent, in the accent) around a solid circle (the person, in
 * ink): the person at the centre, the agent around them. Colours come from the theme's tokens, so it follows light, dark
 * and high contrast; the shapes, not the colours, carry it (a ring with a dot also in grey). The mark is decorative:
 * the name is text (the caller passes `app.name`), and the mark alone is labelled with it.
 */
export function Logo({ name, variant = "wordmark", className }: LogoProps) {
	const mark = (
		<svg
			viewBox="0 0 32 32"
			data-logo="mark"
			role={variant === "mark" ? "img" : undefined}
			aria-label={variant === "mark" ? name : undefined}
			aria-hidden={variant === "mark" ? undefined : true}
			className={cx("shrink-0", variant === "mark" ? (className ?? "size-6") : "size-6")}
		>
			<path
				d="M16 3l11.26 6.5v13L16 29 4.74 22.5v-13z"
				fill="none"
				strokeWidth="3"
				strokeLinejoin="round"
				className="stroke-accent"
			/>
			<circle cx="16" cy="16" r="5" className="fill-ink" />
		</svg>
	);
	if (variant === "mark") {
		return mark;
	}
	return (
		<span data-logo="wordmark" className={cx("inline-flex items-center gap-2", className)}>
			{mark}
			<span className="font-semibold text-base">{name}</span>
		</span>
	);
}
