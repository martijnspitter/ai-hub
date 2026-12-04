// The system clipboard. Only this adapter touches it (ADR-0018).
import { createToken } from "../di/container";

export interface IClipboardAdapter {
	/** Puts text on the clipboard; false when the browser refused (no permission, no secure context). */
	writeText(text: string): Promise<boolean>;
}

export const ClipboardAdapterToken = createToken<IClipboardAdapter>("ClipboardAdapter");

/** The part of the Clipboard API the adapter uses. */
export type ClipboardLike = Pick<Clipboard, "writeText">;

export function createClipboardAdapter(
	clipboard: ClipboardLike | undefined = typeof navigator === "undefined"
		? undefined
		: navigator.clipboard,
): IClipboardAdapter {
	return {
		async writeText(text) {
			try {
				await clipboard?.writeText(text);
				return clipboard !== undefined;
			} catch {
				return false;
			}
		},
	};
}
