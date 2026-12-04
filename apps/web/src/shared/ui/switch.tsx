import { Switch as BaseSwitch } from "@base-ui/react/switch";
import type { ComponentProps } from "react";
import { cx } from "../lib/cx";

/** An on/off switch for a setting that applies at once. Wrap it in a `<label>` or give it an `aria-label`. */
export function Switch({
	className,
	...props
}: Omit<ComponentProps<typeof BaseSwitch.Root>, "className"> & { className?: string }) {
	return (
		<BaseSwitch.Root
			className={cx(
				"inline-flex h-5 w-9 shrink-0 items-center rounded-full border border-line bg-surface-sunken p-0.5 outline-none transition-colors",
				"focus-visible:outline-2 focus-visible:outline-focus focus-visible:outline-offset-2",
				"data-[checked]:border-accent data-[checked]:bg-accent data-[disabled]:pointer-events-none data-[disabled]:opacity-50",
				className,
			)}
			{...props}
		>
			<BaseSwitch.Thumb className="size-3.5 rounded-full bg-ink-muted transition-transform data-[checked]:translate-x-4 data-[checked]:bg-accent-ink" />
		</BaseSwitch.Root>
	);
}
