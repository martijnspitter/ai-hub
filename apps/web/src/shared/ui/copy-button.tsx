import { type ComponentProps, useEffect, useState } from "react";
import { Button } from "./button";
import { Icon } from "./icon";

/** How long the button says the value was copied. */
const copiedForMs = 2000;

export interface CopyButtonProps
	extends Omit<ComponentProps<typeof Button>, "onClick" | "children" | "onCopy"> {
	/** What is copied. */
	readonly value: string;
	/** "Copy", and "Copied" for two seconds after it worked; the caller translates both. */
	readonly label: string;
	readonly copiedLabel: string;
	/** What copying means: the app puts the value on the clipboard (through an action); true when it worked. */
	readonly onCopy: (value: string) => Promise<boolean>;
}

/** A button that copies a value and says so, without holding the value anywhere but the clipboard. */
export function CopyButton({ value, label, copiedLabel, onCopy, ...props }: CopyButtonProps) {
	const [copied, setCopied] = useState(false);

	useEffect(() => {
		if (!copied) {
			return;
		}
		const timer = window.setTimeout(() => setCopied(false), copiedForMs);
		return () => window.clearTimeout(timer);
	}, [copied]);

	return (
		<Button {...props} onClick={() => void onCopy(value).then(setCopied)}>
			<Icon name={copied ? "check" : "copy"} />
			<span aria-live="polite">{copied ? copiedLabel : label}</span>
		</Button>
	);
}
