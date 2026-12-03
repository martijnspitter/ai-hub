import { cx } from "../lib/cx";

export type AvatarShape = "round" | "hexagon" | "square";

export interface AvatarProps {
	/** round: a person; hexagon: reserved for agents; square: the hub itself. */
	readonly shape: AvatarShape;
	/** A person's initials; agents and the hub never get any. */
	readonly initials?: string | null;
	readonly className?: string;
}

/**
 * A small author mark in the unit colour of the nearest `data-unit` (`--unit`). Decorative (`aria-hidden`): the
 * author's name and badges next to it carry the same distinction in words, so colour or shape is never the only cue.
 */
export function Avatar({ shape, initials = null, className }: AvatarProps) {
	if (shape === "hexagon") {
		// Pointy-top and a little taller than wide, so it reads apart from the round person marks beside it.
		return (
			<svg
				viewBox="0 0 20 22"
				aria-hidden="true"
				data-avatar="hexagon"
				className={cx("h-[1.375rem] w-5 shrink-0 fill-(--unit)", className)}
			>
				<polygon points="10,0 20,5.5 20,16.5 10,22 0,16.5 0,5.5" />
				<polygon
					points="10,7 14.5,9.5 14.5,14.5 10,17 5.5,14.5 5.5,9.5"
					className="fill-unit-ink"
				/>
			</svg>
		);
	}
	if (shape === "square") {
		return (
			<span
				aria-hidden="true"
				data-avatar="square"
				className={cx(
					"size-5 shrink-0 rounded-[0.3rem] border border-line bg-surface-sunken",
					className,
				)}
			/>
		);
	}
	return (
		<span
			aria-hidden="true"
			data-avatar="round"
			className={cx(
				"inline-flex size-5 shrink-0 items-center justify-center rounded-full bg-(--unit) font-semibold text-[0.625rem] text-unit-ink leading-none",
				className,
			)}
		>
			{initials}
		</span>
	);
}
