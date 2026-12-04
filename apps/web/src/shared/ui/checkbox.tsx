import { Checkbox as BaseCheckbox } from "@base-ui/react/checkbox";
import type { ComponentProps } from "react";
import { cx } from "../lib/cx";
import { Icon } from "./icon";

/** A checkbox. Wrap it in a `<label>` with its text, or give it an `aria-label`. */
export function Checkbox({
	className,
	...props
}: Omit<ComponentProps<typeof BaseCheckbox.Root>, "className"> & { className?: string }) {
	return (
		<BaseCheckbox.Root
			className={cx(
				"inline-flex size-4 shrink-0 items-center justify-center rounded-sm border border-line bg-surface text-accent-ink outline-none",
				"hover:border-ink-muted focus-visible:outline-2 focus-visible:outline-focus focus-visible:outline-offset-2",
				"data-[checked]:border-accent data-[checked]:bg-accent data-[indeterminate]:border-accent data-[indeterminate]:bg-accent",
				"data-[disabled]:pointer-events-none data-[disabled]:opacity-50",
				className,
			)}
			{...props}
		>
			<BaseCheckbox.Indicator className="group flex">
				<Icon name="check" className="size-3 group-data-[indeterminate]:hidden" />
				<Icon name="minus" className="hidden size-3 group-data-[indeterminate]:block" />
			</BaseCheckbox.Indicator>
		</BaseCheckbox.Root>
	);
}
