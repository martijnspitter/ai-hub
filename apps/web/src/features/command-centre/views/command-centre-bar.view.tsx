import { Autocomplete } from "@base-ui/react/autocomplete";
import { Dialog } from "@base-ui/react/dialog";
import type { ReactNode } from "react";
import { translate } from "@/core/i18n/translate";
import { Icon } from "@/shared/ui/icon";

/** The id of the search box, so a menu that closes can give the focus back to it. */
export const commandCentreInputId = "command-centre-input";

/**
 * The command centre's search bar: the breadcrumb of the view the person drilled into (`Search ›`), the box, whatever
 * the view puts beside it (its accessory dropdown) and, on a phone, the cancel button. It sits inside the list's root.
 */
export function CommandCentreBarView({
	breadcrumb,
	placeholder,
	onSecondary,
	children,
}: {
	breadcrumb: string | null;
	placeholder: string;
	/** `⌘↵` in the box: the highlighted row's secondary action. */
	onSecondary?: () => void;
	children?: ReactNode;
}) {
	return (
		<div className="flex flex-wrap items-center gap-x-2 border-line border-b pl-4">
			{breadcrumb !== null && (
				<span className="flex shrink-0 items-center gap-1 rounded-control bg-surface-sunken px-2 py-0.5 text-ink-muted text-sm">
					{breadcrumb}
					<Icon name="chevronRight" className="size-3.5" />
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
				}}
				className="min-w-0 flex-1 bg-transparent py-3 text-base outline-none placeholder:text-ink-muted"
			/>
			{children && (
				// A phone gives the accessory its own row under the box, so the box keeps the width.
				<div className="flex items-center pr-4 max-md:order-last max-md:basis-full max-md:pb-2">
					{children}
				</div>
			)}
			<Dialog.Close
				aria-label={translate("commandCentre.close")}
				className="sr-only max-md:not-sr-only max-md:px-4 max-md:text-accent-strong max-md:text-base"
			>
				<span className="md:hidden">{translate("common.cancel")}</span>
			</Dialog.Close>
		</div>
	);
}
