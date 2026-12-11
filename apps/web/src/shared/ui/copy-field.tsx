import { cx } from "../lib/cx";
import { CopyButton, type CopyButtonProps } from "./copy-button";
import { Input } from "./input";

export interface CopyFieldProps extends Pick<CopyButtonProps, "label" | "copiedLabel" | "onCopy"> {
	readonly id: string;
	/** The field's label (what the value is called). */
	readonly fieldLabel: string;
	readonly value: string;
	/** What the copy button is called to a screen reader: "Copy the webhook URL". */
	readonly copyAriaLabel: string;
	readonly className?: string;
}

/**
 * A value to paste somewhere else (a webhook URL): read-only, selected whole when focused, with a copy button. It is
 * not a form field: nothing about it is submitted.
 */
export function CopyField({
	id,
	fieldLabel,
	value,
	label,
	copiedLabel,
	copyAriaLabel,
	onCopy,
	className,
}: CopyFieldProps) {
	return (
		<div className={cx("flex min-w-0 flex-col gap-1 text-sm", className)}>
			<label htmlFor={id} className="font-medium">
				{fieldLabel}
			</label>
			<div className="flex gap-2">
				<Input
					id={id}
					readOnly
					value={value}
					spellCheck={false}
					autoComplete="off"
					onFocus={(event) => event.currentTarget.select()}
					className="min-w-0 flex-1 font-mono text-xs"
				/>
				<CopyButton
					value={value}
					label={label}
					copiedLabel={copiedLabel}
					onCopy={onCopy}
					aria-label={copyAriaLabel}
				/>
			</div>
		</div>
	);
}
