import { Menu as BaseMenu } from "@base-ui/react/menu";
import type { ReactElement, ReactNode } from "react";
import { cx } from "../lib/cx";
import { popupClass, popupItemClass } from "./field-styles";
import { KeyCaps } from "./key-caps";

export interface MenuItem {
	readonly id: string;
	readonly label: string;
	/** The action's keys as key caps, when it has some. */
	readonly keys?: readonly string[];
	readonly tone?: "default" | "danger";
	readonly disabled?: boolean;
	/** A menu item runs an action: the caller passes the handler that runs it through the action service. */
	readonly onSelect: () => void;
}

export interface MenuProps {
	readonly trigger: ReactElement;
	readonly items: readonly MenuItem[];
	readonly defaultOpen?: boolean;
	/** Controlled: the caller keeps whether it is open. */
	readonly open?: boolean;
	readonly onOpenChange?: (open: boolean) => void;
	/** Where the focus goes when it closes (default: the trigger). */
	readonly finalFocus?: () => HTMLElement | null;
	/** The label of the list of items. */
	readonly "aria-label"?: string;
	readonly children?: ReactNode;
}

/** A menu of actions: arrow keys, type-ahead and `Esc` come from Base UI; each item shows its keys. */
export function Menu({
	trigger,
	items,
	defaultOpen,
	open,
	onOpenChange,
	finalFocus,
	"aria-label": ariaLabel,
}: MenuProps) {
	return (
		<BaseMenu.Root
			{...(defaultOpen !== undefined ? { defaultOpen } : {})}
			{...(open !== undefined ? { open } : {})}
			{...(onOpenChange ? { onOpenChange: (next: boolean) => onOpenChange(next) } : {})}
		>
			<BaseMenu.Trigger render={trigger} />
			<BaseMenu.Portal>
				<BaseMenu.Positioner sideOffset={6} className="z-50 outline-none">
					<BaseMenu.Popup
						{...(ariaLabel ? { "aria-label": ariaLabel } : {})}
						{...(finalFocus ? { finalFocus: () => finalFocus() } : {})}
						className={cx(popupClass, "min-w-48 p-1")}
					>
						{items.map((item) => (
							<BaseMenu.Item
								key={item.id}
								disabled={item.disabled ?? false}
								onClick={item.onSelect}
								className={cx(
									popupItemClass,
									"justify-between",
									item.tone === "danger" && "text-danger",
								)}
							>
								<span>{item.label}</span>
								{item.keys && item.keys.length > 0 && <KeyCaps keys={item.keys} />}
							</BaseMenu.Item>
						))}
					</BaseMenu.Popup>
				</BaseMenu.Positioner>
			</BaseMenu.Portal>
		</BaseMenu.Root>
	);
}
