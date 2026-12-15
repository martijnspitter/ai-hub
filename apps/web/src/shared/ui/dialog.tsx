import { Dialog as BaseDialog } from "@base-ui/react/dialog";
import { type PointerEvent, type ReactElement, type ReactNode, useRef, useState } from "react";
import { cx } from "../lib/cx";
import { Icon } from "./icon";
import { scrollSurfaceClass } from "./scroll-area";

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
	/**
	 * Where it sits. `center` is the default; on a narrow screen (docs/design/04 §10a) `drawer` slides in from the left
	 * (the sidebar) and `sheet` rises from the bottom (the thread's side panel), both with a close button
	 * (`closeLabel`) and a hidden title; the sheet also closes when its grabber is dragged down.
	 */
	readonly placement?: "center" | "drawer" | "sheet";
	/**
	 * How big it is. A centred dialog: `wide` for a form with several fields. A sheet: `default` is the thread panel's
	 * (78% of the screen), `fit` is as tall as what it holds plus the safe area, up to 70% of the screen (a menu, #673);
	 * its content scrolls beyond that (put the part that scrolls in a `ScrollArea`).
	 */
	readonly size?: "default" | "wide" | "fit";
	/** The label of the drawer's and sheet's close button. */
	readonly closeLabel?: string;
}

/** How far (px) the sheet's grabber must be dragged down to close it. */
const dragToCloseDistance = 80;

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
	placement = "center",
	size = "default",
	closeLabel,
}: DialogProps) {
	if (placement !== "center") {
		return (
			<Overlay
				placement={placement}
				fit={size === "fit"}
				{...(open !== undefined ? { open } : {})}
				{...(onOpenChange ? { onOpenChange } : {})}
				title={title}
				closeLabel={closeLabel ?? title}
			>
				{children}
			</Overlay>
		);
	}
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
							"flex w-full flex-col gap-3 rounded-overlay border border-line bg-surface p-5 text-ink shadow-overlay outline-none",
							size === "wide" ? "max-w-xl" : "max-w-md",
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

/** The drawer and the sheet: a modal (focus trapped, `Esc` and the scrim close it) that touches a screen edge. */
function Overlay({
	placement,
	fit,
	open,
	onOpenChange,
	title,
	closeLabel,
	children,
}: {
	readonly placement: "drawer" | "sheet";
	readonly fit: boolean;
	readonly open?: boolean;
	readonly onOpenChange?: (open: boolean) => void;
	readonly title: string;
	readonly closeLabel: string;
	readonly children?: ReactNode;
}) {
	const [drag, setDrag] = useState(0);
	const start = useRef<number | null>(null);
	const sheet = placement === "sheet";
	const onDown = (event: PointerEvent<HTMLElement>) => {
		start.current = event.clientY;
		event.currentTarget.setPointerCapture(event.pointerId);
	};
	const onMove = (event: PointerEvent<HTMLElement>) => {
		if (start.current !== null) {
			setDrag(Math.max(0, event.clientY - start.current));
		}
	};
	const onUp = () => {
		const far = drag >= dragToCloseDistance;
		start.current = null;
		setDrag(0);
		if (far) {
			onOpenChange?.(false);
		}
	};
	return (
		<BaseDialog.Root
			{...(open !== undefined ? { open } : {})}
			{...(onOpenChange ? { onOpenChange: (next: boolean) => onOpenChange(next) } : {})}
		>
			{/* The drawer stays mounted: its sidebar content loads what the pages link by (channels, the inbox count). */}
			<BaseDialog.Portal keepMounted={!sheet}>
				<BaseDialog.Backdrop className="fixed inset-0 bg-scrim transition-opacity duration-[var(--duration-slow)] data-[ending-style]:opacity-0 data-[starting-style]:opacity-0" />
				<BaseDialog.Viewport
					className={cx(
						"fixed inset-0 flex overflow-hidden",
						sheet ? "items-end justify-center" : "items-stretch justify-start",
					)}
				>
					<BaseDialog.Popup
						style={
							drag > 0 ? { transform: `translateY(${drag}px)`, transition: "none" } : undefined
						}
						className={cx(
							"relative flex flex-col text-ink shadow-overlay outline-none transition-transform duration-[var(--duration-slow)]",
							sheet
								? cx(
										"w-full gap-3 rounded-t-overlay border-line border-t bg-panel",
										scrollSurfaceClass.panel,
										"data-[ending-style]:translate-y-full data-[starting-style]:translate-y-full",
										fit ? "max-h-[70dvh] pb-[max(1rem,env(safe-area-inset-bottom))]" : "h-[78dvh]",
									)
								: cx(
										"h-full w-[min(18.75rem,calc(100vw-3.5rem))] border-line border-r bg-sidebar",
										scrollSurfaceClass.sidebar,
										"data-[ending-style]:-translate-x-full data-[starting-style]:-translate-x-full",
									),
						)}
					>
						{sheet && (
							<div
								data-grabber
								onPointerDown={onDown}
								onPointerMove={onMove}
								onPointerUp={onUp}
								onPointerCancel={onUp}
								className="flex h-11 shrink-0 touch-none items-center justify-center"
							>
								<span aria-hidden="true" className="h-1 w-10 rounded-full bg-line" />
							</div>
						)}
						<BaseDialog.Title className="sr-only">{title}</BaseDialog.Title>
						<BaseDialog.Close
							aria-label={closeLabel}
							className={cx(
								"absolute right-1 flex size-11 items-center justify-center rounded-control text-ink-muted hover:bg-hover hover:text-ink",
								sheet ? "top-0" : "top-1",
							)}
						>
							<Icon name="close" />
						</BaseDialog.Close>
						{children}
					</BaseDialog.Popup>
				</BaseDialog.Viewport>
			</BaseDialog.Portal>
		</BaseDialog.Root>
	);
}
