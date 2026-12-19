// The last part of a pull request's tag when its thread offers an action on it (#445, "View diff"): a button with its
// own rule, like the state and CI parts. Icon only (the tag has no room for words): the name is its tooltip and what
// assistive technology reads. While its request is on its way it shows the running glyph, says it is busy, and ignores
// clicks (a second one would ask the hub again). On a phone (the narrow cut) it is a 44px target, like every control (docs/design/04
// §10a), without making its tag taller: negative margins (`-my-3`) take back what the target adds to the line, and the
// tag lets it show beyond its edge there (`ReferenceTag`).
import type { ComponentProps } from "react";
import { cx } from "../lib/cx";
import { Icon, type IconName } from "./icon";

export interface ReferenceTagActionProps
	extends Omit<ComponentProps<"button">, "children" | "aria-label" | "title"> {
	readonly icon: IconName;
	/** What it does ("View diff"): the tooltip and the accessible name. */
	readonly label: string;
	/** Its request is on its way. */
	readonly pending?: boolean;
}

export function ReferenceTagAction({
	icon,
	label,
	pending = false,
	onClick,
	className,
	type,
	...props
}: ReferenceTagActionProps) {
	return (
		<button
			type={type ?? "button"}
			aria-label={label}
			title={label}
			aria-busy={pending}
			aria-disabled={pending || undefined}
			data-reference-tag-action=""
			data-pending={pending ? "" : undefined}
			onClick={pending ? undefined : onClick}
			className={cx(
				"inline-flex shrink-0 items-center justify-center border-line border-l px-1.5 text-ink-muted hover:bg-hover hover:text-ink",
				"focus-visible:outline-2 focus-visible:outline-focus focus-visible:-outline-offset-2",
				"rounded-r-[calc(var(--radius-control)-1px)] max-md:-my-3 max-md:min-h-11 max-md:min-w-11",
				pending && "cursor-progress",
				className,
			)}
			{...props}
		>
			<Icon
				name={pending ? "running" : icon}
				className={cx("size-3.5", pending && "motion-safe:animate-spin")}
			/>
		</button>
	);
}
