import { Dialog as BaseDialog } from "@base-ui/react/dialog";
import type { ReactElement, ReactNode } from "react";
import { cx } from "../lib/cx";

export interface DialogProps {
	/** The control that opens it (a `Button`); omit when `open` is controlled. */
	readonly trigger?: ReactElement;
	readonly open?: boolean;
	readonly defaultOpen?: boolean;
	readonly onOpenChange?: (open: boolean) => void;
	readonly title: string;
	readonly description?: string;
	readonly children?: ReactNode;
	/** The buttons, primary right-most; one of them usually closes it (`DialogClose`). */
	readonly footer?: ReactNode;
}

/**
 * A modal dialog: focus moves in and returns on close, `Esc` closes, the page behind is inert. The primary action is
 * the right-most button; a destructive confirmation names what is lost in its description.
 */
export function Dialog({
	trigger,
	open,
	defaultOpen,
	onOpenChange,
	title,
	description,
	children,
	footer,
}: DialogProps) {
	return (
		<BaseDialog.Root
			{...(open !== undefined ? { open } : {})}
			{...(defaultOpen !== undefined ? { defaultOpen } : {})}
			{...(onOpenChange ? { onOpenChange } : {})}
		>
			{trigger && <BaseDialog.Trigger render={trigger} />}
			<BaseDialog.Portal>
				<BaseDialog.Backdrop className="fixed inset-0 bg-scrim transition-opacity data-[ending-style]:opacity-0 data-[starting-style]:opacity-0" />
				<BaseDialog.Viewport className="fixed inset-0 flex items-center justify-center overflow-hidden p-4">
					<BaseDialog.Popup
						className={cx(
							"flex w-full max-w-md flex-col gap-3 rounded-overlay border border-line bg-surface p-5 text-ink shadow-overlay outline-none",
							"transition-[opacity,transform] duration-[var(--duration-slow)] data-[ending-style]:scale-[0.98] data-[ending-style]:opacity-0 data-[starting-style]:scale-[0.98] data-[starting-style]:opacity-0",
						)}
					>
						<BaseDialog.Title className="font-semibold text-base">{title}</BaseDialog.Title>
						{description && (
							<BaseDialog.Description className="text-ink-muted text-sm">
								{description}
							</BaseDialog.Description>
						)}
						{children}
						{footer && <div className="flex justify-end gap-2 pt-2">{footer}</div>}
					</BaseDialog.Popup>
				</BaseDialog.Viewport>
			</BaseDialog.Portal>
		</BaseDialog.Root>
	);
}

/** A control inside a `Dialog` that closes it (its own click handler, if any, still runs). */
export const DialogClose = BaseDialog.Close;
