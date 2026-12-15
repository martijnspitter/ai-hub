import { Combobox as BaseCombobox } from "@base-ui/react/combobox";
import { useRef } from "react";
import { cx } from "../lib/cx";
import { fieldClass, popupClass, popupItemClass } from "./field-styles";
import { ScrollFades, scrollViewportClass } from "./scroll-area";
import type { SelectOption } from "./select";

export interface ComboboxProps {
	readonly options: readonly SelectOption[];
	readonly defaultValue?: SelectOption | null;
	readonly onValueChange?: (value: string | null) => void;
	readonly placeholder: string;
	/** What the list says when nothing matches the text. */
	readonly empty: string;
	readonly "aria-label": string;
	readonly className?: string;
}

/** Choose one of many by typing: the list filters as you type. */
export function Combobox({
	options,
	defaultValue,
	onValueChange,
	placeholder,
	empty,
	className,
	"aria-label": ariaLabel,
}: ComboboxProps) {
	const list = useRef<HTMLDivElement>(null);
	return (
		<BaseCombobox.Root
			items={options}
			{...(defaultValue !== undefined ? { defaultValue } : {})}
			onValueChange={(next) => onValueChange?.(next ? (next as SelectOption).value : null)}
		>
			<BaseCombobox.Input
				aria-label={ariaLabel}
				placeholder={placeholder}
				className={cx(fieldClass, className)}
			/>
			<BaseCombobox.Portal>
				<BaseCombobox.Positioner sideOffset={4} className="z-50 outline-none">
					<BaseCombobox.Popup className={cx(popupClass, "w-(--anchor-width) p-1")}>
						<BaseCombobox.Empty className="px-2 py-1.5 text-ink-muted text-sm empty:hidden">
							{empty}
						</BaseCombobox.Empty>
						<div className="relative flex min-h-0 flex-col">
							<BaseCombobox.List
								ref={list}
								className={cx("max-h-64 outline-none", scrollViewportClass.y)}
							>
								{(option: SelectOption) => (
									<BaseCombobox.Item key={option.value} value={option} className={popupItemClass}>
										{option.label}
									</BaseCombobox.Item>
								)}
							</BaseCombobox.List>
							<ScrollFades target={list} />
						</div>
					</BaseCombobox.Popup>
				</BaseCombobox.Positioner>
			</BaseCombobox.Portal>
		</BaseCombobox.Root>
	);
}
