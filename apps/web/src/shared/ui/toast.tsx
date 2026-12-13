import type { ReactNode } from "react";
import { cx } from "../lib/cx";
import { Button } from "./button";

type ToastTone = "neutral" | "success" | "danger";

const tones: Record<ToastTone, string> = {
	neutral: "border-line bg-surface",
	success: "border-success/40 bg-success-soft",
	danger: "border-danger/40 bg-danger-soft",
};

const titleTones: Record<ToastTone, string> = {
	neutral: "text-ink",
	success: "text-success",
	danger: "text-danger",
};

export interface ToastProps {
	readonly title: string;
	readonly hint?: string | null;
	readonly tone?: ToastTone;
	/** The dismiss control's label; omit both for a toast that stays until what it says is resolved. */
	readonly dismissLabel?: string;
	readonly onDismiss?: () => void;
	/** The one thing to do about it (e.g. Reload). */
	readonly action?: { readonly label: string; readonly onAction: () => void };
}

/**
 * One notice (a toast): what happened in words, the hint, an optional action and an optional dismiss control. Errors stay until dismissed. The
 * title carries the meaning; the tone only adds to it.
 */
export function Toast({
	title,
	hint,
	tone = "neutral",
	dismissLabel,
	onDismiss,
	action,
}: ToastProps) {
	return (
		<div
			role={tone === "danger" ? "alert" : "status"}
			className={cx(
				"pointer-events-auto flex flex-wrap items-start gap-x-3 gap-y-2 rounded-panel border p-3 text-sm shadow-overlay",
				tones[tone],
			)}
		>
			<div className="flex min-w-40 flex-1 flex-col gap-1">
				<span className={cx("font-medium", titleTones[tone])}>{title}</span>
				{hint && <span className="text-ink-muted">{hint}</span>}
			</div>
			{(action || (onDismiss && dismissLabel)) && (
				<div className="ml-auto flex items-start gap-2">
					{action && (
						<Button variant="secondary" className="px-2 py-0.5 text-xs" onClick={action.onAction}>
							{action.label}
						</Button>
					)}
					{onDismiss && dismissLabel && (
						<Button variant="ghost" className="px-2 py-0.5 text-xs" onClick={onDismiss}>
							{dismissLabel}
						</Button>
					)}
				</div>
			)}
		</div>
	);
}

/** The top-right stack the toasts sit in, below the page headers: never over the composer or the command centre: a list, so wrap each `Toast` in an `li`. */
export function ToastRegion({ label, children }: { label: string; children: ReactNode }) {
	return (
		<ul
			aria-label={label}
			className="pointer-events-none fixed top-16 right-4 z-50 flex w-80 flex-col gap-2"
		>
			{children}
		</ul>
	);
}
