import { Tabs as BaseTabs } from "@base-ui/react/tabs";
import type { ReactNode } from "react";
import { cx } from "../lib/cx";
import { ScrollArea } from "./scroll-area";

interface TabItem {
	readonly value: string;
	readonly label: string;
	readonly content: ReactNode;
}

export interface TabsProps {
	readonly tabs: readonly TabItem[];
	readonly defaultValue?: string;
	readonly value?: string;
	readonly onValueChange?: (value: string) => void;
	readonly "aria-label": string;
	/** The tabs' root: a column that fills its parent when it is given `flex min-h-0 flex-1 flex-col`. */
	readonly className?: string;
	/**
	 * The open panel scrolls inside while the tabs stay put (give the root `flex min-h-0 flex-1 flex-col`); otherwise it is
	 * as tall as its content.
	 */
	readonly panelScrolls?: boolean;
}

/** Tabs: one panel at a time; arrow keys move between tabs. */
export function Tabs({
	tabs,
	defaultValue,
	value,
	onValueChange,
	"aria-label": ariaLabel,
	className,
	panelScrolls = false,
}: TabsProps) {
	return (
		<BaseTabs.Root
			{...(className ? { className } : {})}
			{...(value !== undefined ? { value } : { defaultValue: defaultValue ?? tabs[0]?.value })}
			onValueChange={(next) => onValueChange?.(String(next))}
		>
			<ScrollArea axis="x" className="flex-none border-line border-b">
				<BaseTabs.List aria-label={ariaLabel} className="relative flex w-max min-w-full gap-1">
					{tabs.map((tab) => (
						<BaseTabs.Tab
							key={tab.value}
							value={tab.value}
							// A row wider than its box scrolls; the tab you chose comes into view.
							onClick={(event) =>
								event.currentTarget.scrollIntoView?.({ block: "nearest", inline: "nearest" })
							}
							className={cx(
								"shrink-0 whitespace-nowrap rounded-t-control px-3 py-1.5 font-medium text-ink-muted text-sm outline-none",
								"hover:text-ink focus-visible:outline-2 focus-visible:outline-focus focus-visible:-outline-offset-2",
								"data-[active]:text-ink",
							)}
						>
							{tab.label}
						</BaseTabs.Tab>
					))}
					<BaseTabs.Indicator className="absolute bottom-0 left-(--active-tab-left) h-0.5 w-(--active-tab-width) bg-accent transition-[left,width]" />
				</BaseTabs.List>
			</ScrollArea>
			{tabs.map((tab) => (
				<BaseTabs.Panel
					key={tab.value}
					value={tab.value}
					className={cx("pt-3 outline-none", panelScrolls && "flex min-h-0 flex-1 flex-col")}
				>
					{panelScrolls ? <ScrollArea className="flex-1">{tab.content}</ScrollArea> : tab.content}
				</BaseTabs.Panel>
			))}
		</BaseTabs.Root>
	);
}
