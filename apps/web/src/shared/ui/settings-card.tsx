import { type ComponentProps, type ReactNode, useId } from "react";
import { cx } from "../lib/cx";
import { Card } from "./card";

export interface SettingsCardProps extends Omit<ComponentProps<typeof Card>, "title"> {
	/** The card's heading (an `h2`), also its name as a region. */
	title: ReactNode;
	description?: ReactNode;
	/** Controls at the top right: a button, a switch, a filter. */
	actions?: ReactNode;
	/** Spans the whole row of the page's grid: for tables and lists. Small cards sit two per row. */
	wide?: boolean;
}

/**
 * One section of a settings page (docs/design/04 §10b): a card with a title, an optional description and actions at the
 * top right, then its body. Built on `Card`; place it in a `SettingsPage`. It holds no copy: the caller passes the text.
 */
export function SettingsCard({
	title,
	description,
	actions,
	wide = false,
	className,
	children,
	...props
}: SettingsCardProps) {
	const id = useId();
	return (
		<Card
			aria-labelledby={id}
			data-wide={wide ? "" : undefined}
			className={cx("flex min-w-0 flex-col gap-4", wide && "col-span-full", className)}
			{...props}
		>
			<header className="flex flex-wrap items-start justify-between gap-x-4 gap-y-2">
				<div className="flex min-w-0 flex-1 flex-col gap-1">
					<h2 id={id} className="font-semibold text-base">
						{title}
					</h2>
					{description && <p className="text-ink-muted text-sm">{description}</p>}
				</div>
				{actions && <div className="flex shrink-0 items-center gap-2">{actions}</div>}
			</header>
			{children && <div className="flex min-w-0 flex-col gap-3">{children}</div>}
		</Card>
	);
}
