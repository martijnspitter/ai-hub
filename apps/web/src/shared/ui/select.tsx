import { Select as BaseSelect } from "@base-ui/react/select";
import { useRef } from "react";
import { cx } from "../lib/cx";
import { fieldClass, popupClass, popupItemClass } from "./field-styles";
import { Icon } from "./icon";
import { ScrollFades, scrollViewportClass } from "./scroll-area";

export interface SelectOption {
	readonly value: string;
	readonly label: string;
}

export interface SelectProps {
	readonly options: readonly SelectOption[];
	readonly value?: string | null;
	readonly defaultValue?: string | null;
	readonly onValueChange?: (value: string) => void;
	readonly placeholder: string;
	readonly "aria-label": string;
	readonly disabled?: boolean;
	readonly className?: string;
}

/** Choose one of a few fixed options (for a long or searchable list use `Combobox`). */
export function Select({
	options,
	value,
	defaultValue,
	onValueChange,
	placeholder,
	disabled,
	className,
	"aria-label": ariaLabel,
}: SelectProps) {
	const list = useRef<HTMLDivElement>(null);
	return (
		<BaseSelect.Root
			items={options}
			{...(value !== undefined ? { value } : {})}
			{...(defaultValue !== undefined ? { defaultValue } : {})}
			{...(disabled ? { disabled } : {})}
			onValueChange={(next) => onValueChange?.(String(next))}
		>
			<BaseSelect.Trigger
				aria-label={ariaLabel}
				className={cx(fieldClass, "flex items-center justify-between gap-2 text-left", className)}
			>
				<BaseSelect.Value placeholder={placeholder} className="data-[placeholder]:text-ink-muted" />
				<BaseSelect.Icon className="text-ink-muted">
					<Icon name="chevrons" />
				</BaseSelect.Icon>
			</BaseSelect.Trigger>
			<BaseSelect.Portal>
				<BaseSelect.Positioner sideOffset={4} className="z-50 outline-none">
					<BaseSelect.Popup className={cx(popupClass, "min-w-(--anchor-width) p-1")}>
						<div className="relative flex min-h-0 flex-col">
							<BaseSelect.List
								ref={list}
								className={cx("max-h-(--available-height) outline-none", scrollViewportClass.y)}
							>
								{options.map((option) => (
									<BaseSelect.Item
										key={option.value}
										value={option.value}
										className={cx(popupItemClass, "grid grid-cols-[1rem_1fr]")}
									>
										<BaseSelect.ItemIndicator className="col-start-1">
											<Icon name="check" />
										</BaseSelect.ItemIndicator>
										<BaseSelect.ItemText className="col-start-2">
											{option.label}
										</BaseSelect.ItemText>
									</BaseSelect.Item>
								))}
							</BaseSelect.List>
							<ScrollFades target={list} />
						</div>
					</BaseSelect.Popup>
				</BaseSelect.Positioner>
			</BaseSelect.Portal>
		</BaseSelect.Root>
	);
}
