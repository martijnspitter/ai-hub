import type { ComponentProps } from "react";
import { cx } from "../lib/cx";
import { Icon, type IconName } from "./icon";
import { Tooltip } from "./tooltip";

export interface IconButtonProps
	extends Omit<ComponentProps<"button">, "children" | "aria-label" | "title"> {
	readonly icon: IconName;
	/** The control's name for assistive technology ("Hide threads"). */
	readonly label: string;
	/** What the tooltip says: the name and its key ("Hide threads · ["). Defaults to the label. */
	readonly hint?: string;
	/** A toggle's state: `aria-pressed` for one that stays what it is, `aria-expanded` for one that shows or hides a region. */
	readonly pressed?: boolean;
	readonly expanded?: boolean;
}

/**
 * An icon-only button: a named icon, an `aria-label`, a tooltip with the name and its key on hover and focus, and a
 * hit area of 44×44px on touch screens (docs/design/04 §7 and §10).
 */
export function IconButton({
	icon,
	label,
	hint,
	pressed,
	expanded,
	className,
	type,
	...props
}: IconButtonProps) {
	return (
		<Tooltip label={hint ?? label}>
			<button
				type={type ?? "button"}
				aria-label={label}
				{...(pressed !== undefined ? { "aria-pressed": pressed } : {})}
				{...(expanded !== undefined ? { "aria-expanded": expanded } : {})}
				className={cx(
					"inline-flex size-8 shrink-0 items-center justify-center rounded-control text-ink-muted transition-colors hover:bg-hover hover:text-ink",
					"focus-visible:outline-2 focus-visible:outline-focus focus-visible:outline-offset-2",
					"max-md:size-11 pointer-coarse:size-11",
					className,
				)}
				{...props}
			>
				<Icon name={icon} />
			</button>
		</Tooltip>
	);
}
