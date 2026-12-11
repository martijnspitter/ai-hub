import type { ChangeEvent, ReactNode } from "react";
import { cx } from "../lib/cx";

export interface FilePickButtonProps {
	/** What the button says and a screen reader reads. */
	readonly children: ReactNode;
	/** The file types the picker offers (`.pem`). */
	readonly accept?: string;
	readonly disabled?: boolean;
	/** The admin picked a file. Reading it is the caller's business (an adapter); the same file can be picked again. */
	readonly onPick: (file: File) => void;
	readonly className?: string;
}

/**
 * A button that opens the system's file picker. The input is visually hidden but real, so the keyboard, a screen reader
 * and tests reach it like any file input; the label looks like a `Button`.
 */
export function FilePickButton({
	children,
	accept,
	disabled,
	onPick,
	className,
}: FilePickButtonProps) {
	const change = (event: ChangeEvent<HTMLInputElement>) => {
		const file = event.target.files?.[0];
		event.target.value = "";
		if (file) {
			onPick(file);
		}
	};
	return (
		<label
			className={cx(
				"inline-flex cursor-pointer items-center justify-center gap-2 rounded-control border border-line bg-surface px-3 py-1.5 font-medium text-ink text-sm transition-colors hover:bg-hover",
				"has-[:focus-visible]:outline-2 has-[:focus-visible]:outline-focus has-[:focus-visible]:outline-offset-2",
				"has-[:disabled]:pointer-events-none has-[:disabled]:opacity-50",
				className,
			)}
		>
			<input
				type="file"
				className="sr-only"
				{...(accept ? { accept } : {})}
				{...(disabled ? { disabled } : {})}
				onChange={change}
			/>
			{children}
		</label>
	);
}
