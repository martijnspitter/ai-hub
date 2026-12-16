import type { ReactNode } from "react";

/**
 * A page of Settings (docs/design/04 §10b): its head (title, description) and a full-width body that lays its cards out.
 * One column on a phone and on a narrow page; from 60rem of page width (a 1280px window beside the sidebar) small
 * `SettingsCard`s sit two per row and a `wide` one spans the row. A container query, not the window's width, so the
 * workshop can show the phone beside the desktop. The shell pads the page; this holds no copy.
 */
export function SettingsPage({
	title,
	description,
	children,
}: {
	title: string;
	description: string;
	children: ReactNode;
}) {
	return (
		<div className="@container flex flex-col gap-6" data-settings-page="">
			<header className="flex flex-col gap-1">
				<h1 className="font-semibold text-2xl">{title}</h1>
				<p className="text-ink-muted text-sm">{description}</p>
			</header>
			<div className="grid grid-cols-1 items-start gap-4 @min-[60rem]:grid-cols-2">{children}</div>
		</div>
	);
}
