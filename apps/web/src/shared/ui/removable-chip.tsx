import type { ComponentProps } from "react";
import { cx } from "../lib/cx";
import { Icon } from "./icon";

export interface RemovableChipProps extends Omit<ComponentProps<"span">, "children"> {
	/** What the chip says ("For Anna's agent"). */
	readonly label: string;
	/** The remove button's name for assistive technology: what removing does. */
	readonly removeLabel: string;
	readonly onRemove: () => void;
}

/**
 * A chip the person can take away again: a pill with its words and a button with a cross. Something that applies
 * until it is removed (the agent a message is for, #833), not a tag. The button is 44px on touch screens.
 */
export function RemovableChip({
	label,
	removeLabel,
	onRemove,
	className,
	...props
}: RemovableChipProps) {
	return (
		<span
			className={cx(
				"inline-flex items-center gap-1 rounded-full bg-accent-soft py-0.5 ps-2.5 pe-1 font-medium text-accent-strong text-xs",
				className,
			)}
			{...props}
		>
			<span>{label}</span>
			<button
				type="button"
				aria-label={removeLabel}
				onClick={onRemove}
				className={cx(
					"inline-flex size-5 items-center justify-center rounded-full transition-colors hover:bg-hover",
					"focus-visible:outline-2 focus-visible:outline-focus focus-visible:outline-offset-1",
					"max-md:size-11 pointer-coarse:size-11",
				)}
			>
				<Icon name="close" />
			</button>
		</span>
	);
}
