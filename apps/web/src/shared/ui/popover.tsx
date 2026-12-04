import { Popover as BasePopover } from "@base-ui/react/popover";
import type { ReactElement, ReactNode } from "react";
import { cx } from "../lib/cx";
import { popupClass } from "./field-styles";

export interface PopoverProps {
	readonly trigger: ReactElement;
	readonly title?: string;
	readonly defaultOpen?: boolean;
	readonly children: ReactNode;
	readonly className?: string;
}

/** A small floating panel anchored to its trigger, for content that is more than a menu and less than a dialog. */
export function Popover({ trigger, title, defaultOpen, children, className }: PopoverProps) {
	return (
		<BasePopover.Root {...(defaultOpen !== undefined ? { defaultOpen } : {})}>
			<BasePopover.Trigger render={trigger} />
			<BasePopover.Portal>
				<BasePopover.Positioner sideOffset={6} className="z-50 outline-none">
					<BasePopover.Popup className={cx(popupClass, "flex w-72 flex-col gap-2 p-3", className)}>
						{title && (
							<BasePopover.Title className="font-medium text-sm">{title}</BasePopover.Title>
						)}
						{children}
					</BasePopover.Popup>
				</BasePopover.Positioner>
			</BasePopover.Portal>
		</BasePopover.Root>
	);
}
