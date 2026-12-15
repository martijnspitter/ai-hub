import { Menu as BaseMenu } from "@base-ui/react/menu";
import { cloneElement, type ReactElement, type ReactNode, useState } from "react";
import { cx } from "../lib/cx";
import { Dialog } from "./dialog";
import { popupClass, popupItemClass } from "./field-styles";
import { KeyCaps } from "./key-caps";
import { ScrollArea } from "./scroll-area";

interface MenuItem {
	readonly id: string;
	readonly label: string;
	/** The action's keys as key caps, when it has some. */
	readonly keys?: readonly string[];
	readonly tone?: "default" | "danger";
	readonly disabled?: boolean;
	/** A menu item runs an action: the caller passes the handler that runs it through the action service. */
	readonly onSelect: () => void;
}

export interface MenuProps {
	readonly trigger: ReactElement;
	readonly items: readonly MenuItem[];
	readonly defaultOpen?: boolean;
	/** Controlled: the caller keeps whether it is open. */
	readonly open?: boolean;
	readonly onOpenChange?: (open: boolean) => void;
	/** Where the focus goes when it closes (default: the trigger). */
	readonly finalFocus?: () => HTMLElement | null;
	/** The label of the list of items. */
	readonly "aria-label"?: string;
	readonly children?: ReactNode;
	/**
	 * On a phone (the caller knows: `layout.narrow`) the menu is a sheet that rises from the bottom, its items 44px
	 * tall, instead of a popup next to the trigger; the sheet is as tall as its items (up to 70% of the screen, #673); `title` heads the sheet and `closeLabel` names its close button.
	 */
	readonly sheet?: { readonly title: string; readonly closeLabel: string } | undefined;
}

/** A menu of actions: arrow keys, type-ahead and `Esc` come from Base UI; each item shows its keys. */
export function Menu({
	trigger,
	items,
	defaultOpen,
	open,
	onOpenChange,
	finalFocus,
	"aria-label": ariaLabel,
	sheet,
}: MenuProps) {
	if (sheet) {
		return <MenuSheet trigger={trigger} items={items} {...sheet} />;
	}
	return (
		<BaseMenu.Root
			{...(defaultOpen !== undefined ? { defaultOpen } : {})}
			{...(open !== undefined ? { open } : {})}
			{...(onOpenChange ? { onOpenChange: (next: boolean) => onOpenChange(next) } : {})}
		>
			<BaseMenu.Trigger render={trigger} />
			<BaseMenu.Portal>
				<BaseMenu.Positioner sideOffset={6} className="z-50 outline-none">
					<BaseMenu.Popup
						{...(ariaLabel ? { "aria-label": ariaLabel } : {})}
						{...(finalFocus ? { finalFocus: () => finalFocus() } : {})}
						className={cx(popupClass, "min-w-48 p-1")}
					>
						{items.map((item) => (
							<BaseMenu.Item
								key={item.id}
								disabled={item.disabled ?? false}
								onClick={item.onSelect}
								className={cx(
									popupItemClass,
									"justify-between",
									item.tone === "danger" && "text-danger",
								)}
							>
								<span>{item.label}</span>
								{item.keys && item.keys.length > 0 && <KeyCaps keys={item.keys} />}
							</BaseMenu.Item>
						))}
					</BaseMenu.Popup>
				</BaseMenu.Positioner>
			</BaseMenu.Portal>
		</BaseMenu.Root>
	);
}

/** The menu on a phone: a bottom sheet of full-width, 44px items; choosing one closes it and runs the item. */
function MenuSheet({
	trigger,
	items,
	title,
	closeLabel,
}: {
	readonly trigger: ReactElement;
	readonly items: readonly MenuItem[];
	readonly title: string;
	readonly closeLabel: string;
}) {
	const [open, setOpen] = useState(false);
	return (
		<>
			{cloneElement(trigger as ReactElement<{ onClick?: () => void }>, {
				onClick: () => setOpen(true),
			})}
			<Dialog
				placement="sheet"
				size="fit"
				open={open}
				onOpenChange={setOpen}
				title={title}
				closeLabel={closeLabel}
			>
				{/* The sheet fits these (#673): the title stays and the items scroll when there are more than fit. */}
				<div className="flex min-h-0 flex-col gap-2 px-4">
					<p aria-hidden="true" className="shrink-0 pr-12 font-semibold text-base">
						{title}
					</p>
					<ScrollArea>
						<ul className="flex flex-col">
							{items.map((item) => (
								<li key={item.id}>
									<button
										type="button"
										disabled={item.disabled ?? false}
										onClick={() => {
											setOpen(false);
											item.onSelect();
										}}
										className={cx(
											"flex min-h-11 w-full items-center rounded-control px-3 text-left text-sm hover:bg-hover disabled:pointer-events-none disabled:opacity-50",
											item.tone === "danger" && "text-danger",
										)}
									>
										{item.label}
									</button>
								</li>
							))}
						</ul>
					</ScrollArea>
				</div>
			</Dialog>
		</>
	);
}
