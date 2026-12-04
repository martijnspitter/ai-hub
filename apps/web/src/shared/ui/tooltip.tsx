import { Tooltip as BaseTooltip } from "@base-ui/react/tooltip";
import type { ReactElement } from "react";
import { cx } from "../lib/cx";
import { popupClass } from "./field-styles";

export interface TooltipProps {
	/** The element the tooltip describes (an icon button, say). */
	readonly children: ReactElement;
	/** Short text; it repeats or adds to the control's own name, never replaces it. */
	readonly label: string;
	readonly defaultOpen?: boolean;
}

/** A short hint on hover and focus. Wrap the app (or a page) in `TooltipProvider` once so the delays are shared. */
export function Tooltip({ children, label, defaultOpen }: TooltipProps) {
	return (
		<BaseTooltip.Root {...(defaultOpen !== undefined ? { defaultOpen } : {})}>
			<BaseTooltip.Trigger render={children} />
			<BaseTooltip.Portal>
				<BaseTooltip.Positioner sideOffset={6} className="z-50">
					<BaseTooltip.Popup className={cx(popupClass, "px-2 py-1 text-xs")}>
						{label}
					</BaseTooltip.Popup>
				</BaseTooltip.Positioner>
			</BaseTooltip.Portal>
		</BaseTooltip.Root>
	);
}

export const TooltipProvider = BaseTooltip.Provider;
