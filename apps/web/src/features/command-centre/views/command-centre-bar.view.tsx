import { Autocomplete } from "@base-ui/react/autocomplete";
import { Dialog } from "@base-ui/react/dialog";
import type { ReactNode } from "react";
import { translate } from "@/core/i18n/translate";
import { cx } from "@/shared/lib/cx";
import { Icon } from "@/shared/ui/icon";
import { IconButton } from "@/shared/ui/icon-button";

/** The id of the search box, so a menu that closes can give the focus back to it. */
export const commandCentreInputId = "command-centre-input";

/**
 * The command centre's search bar: in a view, the back button and the breadcrumb of the view (`‹ Search ›`), then the
 * box, whatever the view puts beside it (its accessory dropdown) and, on a phone, the cancel button. It sits inside the
 * list's root.
 */
export function CommandCentreBarView({
	breadcrumb,
	placeholder,
	onSecondary,
	onBack,
	children,
}: {
	breadcrumb: string | null;
	placeholder: string;
	/** `⌘↵` in the box: the highlighted row's secondary action. */
	onSecondary?: () => void;
	/** Back one view (#687): the button, and `Backspace` in an empty box. None at the root. */
	onBack?: () => void;
	children?: ReactNode;
}) {
	return (
		<div
			className={cx(
				"flex flex-wrap items-center gap-x-2 border-line border-b max-md:gap-x-1",
				// On a phone the back button's 44px hit area is the inset, so the box keeps the width.
				onBack ? "pl-2 max-md:pl-0" : "pl-4",
			)}
		>
			{onBack && (
				<IconButton
					icon="chevronLeft"
					label={translate("commandCentre.back")}
					hint={translate("commandCentre.backHint")}
					onClick={onBack}
				/>
			)}
			{breadcrumb !== null && (
				<span className="flex shrink-0 items-center gap-1 rounded-control bg-surface-sunken px-2 py-0.5 text-ink-muted text-sm">
					{breadcrumb}
					<Icon name="chevronRight" className="size-3.5 max-md:hidden" />
				</span>
			)}
			<Autocomplete.Input
				id={commandCentreInputId}
				// A pushed view replaces the body, so the box is new: it takes the focus again.
				autoFocus
				aria-label={translate("commandCentre.search")}
				placeholder={placeholder}
				onKeyDown={(event) => {
					if (onSecondary && event.key === "Enter" && (event.metaKey || event.ctrlKey)) {
						event.preventDefault();
						onSecondary();
					}
					// Only an empty box goes back: deleting text never jumps.
					if (onBack && event.key === "Backspace" && event.currentTarget.value === "") {
						event.preventDefault();
						onBack();
					}
				}}
				className="min-w-0 flex-1 bg-transparent py-3 text-base outline-none placeholder:text-ink-muted"
			/>
			{children && (
				// A phone gives the accessory its own row under the box, so the box keeps the width.
				<div
					className={cx(
						"flex items-center pr-4 max-md:order-last max-md:basis-full max-md:pb-2",
						onBack && "max-md:pl-4",
					)}
				>
					{children}
				</div>
			)}
			<Dialog.Close
				aria-label={translate("commandCentre.close")}
				className="sr-only max-md:not-sr-only max-md:px-3 max-md:text-accent-strong max-md:text-base"
			>
				<span className="md:hidden">{translate("common.cancel")}</span>
			</Dialog.Close>
		</div>
	);
}
