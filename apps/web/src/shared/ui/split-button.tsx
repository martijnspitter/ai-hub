import type { ComponentProps, ReactNode } from "react";
import { cx } from "../lib/cx";
import { Button, type ButtonProps } from "./button";
import { Icon } from "./icon";
import { Menu, type MenuProps } from "./menu";
import { Tooltip } from "./tooltip";

type SplitVariant = "primary" | "secondary";

export interface SplitButtonMenu {
	/** The chevron's name for assistive technology ("More send options"). The caller passes it translated. */
	readonly label: string;
	/** What the chevron's tooltip says; defaults to the label. */
	readonly hint?: string;
	/** The variants of the action: each runs an action through the action service, as a `Menu` item does. */
	readonly items: MenuProps["items"];
	/** The chevron alone is disabled (say, no variant can run now); the primary part has its own `disabled`. */
	readonly disabled?: boolean;
	/** On a phone (the caller passes `layout.narrow`) the menu is a bottom sheet of 44px items, as `Menu`'s. */
	readonly sheet?: MenuProps["sheet"];
}

export interface SplitButtonProps extends Omit<ButtonProps, "variant" | "asChild"> {
	readonly variant?: SplitVariant;
	readonly menu: SplitButtonMenu;
	/** The primary part's label. */
	readonly children: ReactNode;
}

/** The hit area is 44px high on a phone and on touch screens (docs/design/04 §10a); the chevron is as wide. */
const touchClass = "max-md:min-h-11 pointer-coarse:min-h-11";

const dividers: Record<SplitVariant, string> = {
	primary: "border-l border-accent-ink/40",
	secondary: "-ml-px border border-line",
};

/** The chevron: a named, tooltipped button. It takes the props `Menu` hands its trigger (handlers, ARIA, ref). */
function ChevronTrigger({
	label,
	hint,
	variant,
	className,
	...props
}: ComponentProps<"button"> & {
	readonly label: string;
	readonly hint: string;
	readonly variant: SplitVariant;
}) {
	return (
		<Tooltip label={hint}>
			<Button
				type="button"
				variant={variant}
				aria-label={label}
				className={cx(
					"rounded-l-none px-2 max-md:min-w-11 pointer-coarse:min-w-11",
					touchClass,
					dividers[variant],
					className,
				)}
				{...props}
			>
				<Icon name="chevronDown" />
			</Button>
		</Tooltip>
	);
}

/**
 * An action with variants (docs/design/04 §10): the action people take most, with its variants one chevron away. The
 * primary part runs the action as a `Button` does (`type="submit"` sends a form); the joined chevron opens a `Menu` of
 * the variants. The chevron comes right after the primary part in the tab order and opens with `Enter`, `Space` or
 * `↓`. The two parts disable separately (`disabled` and `menu.disabled`). No copy inside: the caller passes the labels.
 */
export function SplitButton({
	variant = "primary",
	menu,
	className,
	children,
	...props
}: SplitButtonProps) {
	return (
		<div className="inline-flex shrink-0 items-stretch">
			<Button variant={variant} className={cx("rounded-r-none", touchClass, className)} {...props}>
				{children}
			</Button>
			<Menu
				aria-label={menu.label}
				items={menu.items}
				sheet={menu.sheet}
				trigger={
					<ChevronTrigger
						label={menu.label}
						hint={menu.hint ?? menu.label}
						variant={variant}
						disabled={menu.disabled ?? false}
						{...(menu.sheet ? { "aria-haspopup": "dialog" } : {})}
					/>
				}
			/>
		</div>
	);
}
