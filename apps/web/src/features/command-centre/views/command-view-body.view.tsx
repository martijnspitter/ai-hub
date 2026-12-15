import { Autocomplete } from "@base-ui/react/autocomplete";
import type { CommandViewDefinition } from "@/core/actions/command-view";
import { translate } from "@/core/i18n/translate";
import { cx } from "@/shared/lib/cx";
import { Badge } from "@/shared/ui/badge";
import { Icon } from "@/shared/ui/icon";
import { KeyCaps } from "@/shared/ui/key-caps";
import { Menu } from "@/shared/ui/menu";
import { ScrollArea } from "@/shared/ui/scroll-area";
import { Select } from "@/shared/ui/select";
import type { CommandViewRowViewModel } from "../types/command-centre.types";
import { useCommandView } from "../use-cases/use-command-view.use-case";
import { CommandCentreBarView, commandCentreInputId } from "./command-centre-bar.view";

/**
 * A view the person drilled into (#403): the search bar with its breadcrumb, accessory and chips, the rows the view's
 * source answers, the detail pane of the highlighted row (wide screens only), and the hints for `↵`, `⌘↵` and `⌘K`.
 */
export function CommandViewBodyView({ definition }: { definition: CommandViewDefinition }) {
	const { viewModel, handlers } = useCommandView(definition);
	const Detail = definition.Detail;
	return (
		<Autocomplete.Root
			open
			inline
			items={viewModel.rows}
			filter={null}
			value={viewModel.query}
			onValueChange={(value, details) => {
				if (details.reason !== "item-press") {
					handlers.onQueryChange(value);
				}
			}}
			onItemHighlighted={(row: CommandViewRowViewModel | undefined) =>
				handlers.onHighlight(row?.id ?? null)
			}
			itemToStringValue={(row: CommandViewRowViewModel) => row.label}
			autoHighlight="always"
			keepHighlight
		>
			<CommandCentreBarView
				breadcrumb={viewModel.breadcrumb}
				placeholder={viewModel.placeholder}
				onSecondary={handlers.onRunSecondary}
				onBack={handlers.onBack}
			>
				{viewModel.accessory && (
					<Select
						aria-label={viewModel.accessory.label}
						placeholder={viewModel.accessory.label}
						options={viewModel.accessory.options}
						value={viewModel.accessory.value}
						onValueChange={handlers.onAccessoryChange}
						className="w-auto max-w-40 py-1 text-sm"
					/>
				)}
			</CommandCentreBarView>
			{viewModel.chips.length > 0 && (
				<ul
					aria-label={translate("commandCentre.chips")}
					className="flex flex-wrap gap-2 border-line border-b px-4 py-2"
				>
					{viewModel.chips.map((chip) => (
						<li key={chip.key}>
							<Badge tone="accent" className="gap-1.5 py-1 pr-1 pl-2.5 text-sm">
								<span>{chip.label}</span>
								<button
									type="button"
									aria-label={translate("commandCentre.chip.remove", { chip: chip.label })}
									title={translate("commandCentre.chip.remove", { chip: chip.label })}
									onClick={() => handlers.onQueryChange(chip.withoutQuery)}
									className="rounded-full p-0.5 hover:bg-hover focus-visible:outline-2 focus-visible:outline-focus"
								>
									<Icon name="close" className="size-3.5" />
								</button>
							</Badge>
						</li>
					))}
				</ul>
			)}
			<div className="flex min-h-0 flex-1">
				<ScrollArea className="flex-1">
					{viewModel.notice && viewModel.notice.kind !== "idle" && (
						<div role={viewModel.notice.role} className="flex flex-col gap-2 px-4 py-6 text-sm">
							<p
								className={cx(viewModel.notice.role === "alert" ? "text-danger" : "text-ink-muted")}
							>
								{viewModel.notice.title}
							</p>
							{viewModel.notice.help.length > 0 && (
								<ul className="flex list-disc flex-col gap-1 pl-5 text-ink-muted">
									{viewModel.notice.help.map((line) => (
										<li key={line}>{line}</li>
									))}
								</ul>
							)}
						</div>
					)}
					<Autocomplete.List aria-label={viewModel.breadcrumb} className="py-1">
						{(row: CommandViewRowViewModel) => (
							<Autocomplete.Item
								key={row.id}
								value={row}
								onClick={() => handlers.onRun(row.id)}
								className="flex cursor-default flex-col px-4 py-2 text-sm outline-none max-md:min-h-12 data-highlighted:bg-selected"
							>
								<span className="truncate">{row.label}</span>
								{row.hint !== "" && (
									<span className="truncate text-ink-muted text-xs">{row.hint}</span>
								)}
							</Autocomplete.Item>
						)}
					</Autocomplete.List>
					{viewModel.notice?.kind === "idle" && (
						<div role={viewModel.notice.role} className="flex flex-col gap-2 px-4 py-6 text-sm">
							<p
								className={cx(viewModel.notice.role === "alert" ? "text-danger" : "text-ink-muted")}
							>
								{viewModel.notice.title}
							</p>
							{viewModel.notice.help.length > 0 && (
								<ul className="flex list-disc flex-col gap-1 pl-5 text-ink-muted">
									{viewModel.notice.help.map((line) => (
										<li key={line}>{line}</li>
									))}
								</ul>
							)}
						</div>
					)}
				</ScrollArea>
				{viewModel.detail && Detail && (
					<aside className="flex w-80 shrink-0 flex-col border-line border-l">
						<ScrollArea className="flex-1">
							<Detail item={viewModel.detail.item} />
						</ScrollArea>
					</aside>
				)}
			</div>
			<div className="flex items-center justify-end gap-4 border-line border-t px-4 py-2 text-ink-muted text-xs max-md:hidden">
				<span className="flex items-center gap-1.5">
					{translate("commandCentre.hint.run")}
					<KeyCaps keys={viewModel.keys.run} />
				</span>
				{viewModel.keys.secondary.length > 0 && (
					<span className="flex items-center gap-1.5">
						{translate("commandCentre.hint.secondary")}
						<KeyCaps keys={viewModel.keys.secondary} />
					</span>
				)}
				<Menu
					aria-label={translate("commandCentre.actions.label")}
					open={viewModel.actionsOpen}
					onOpenChange={handlers.onActionsOpenChange}
					finalFocus={() => document.getElementById(commandCentreInputId)}
					trigger={
						<button
							type="button"
							disabled={viewModel.highlightedId === null}
							className="flex items-center gap-1.5 rounded-control px-1.5 py-0.5 hover:bg-hover disabled:opacity-50"
						>
							{translate("commandCentre.hint.actions")}
							<KeyCaps keys={viewModel.keys.actions} />
						</button>
					}
					items={viewModel.actionEntries.map((entry) => ({
						id: String(entry.index),
						label: entry.label,
						keys: entry.keys,
						onSelect: () => handlers.onRunAction(entry.index),
					}))}
				/>
			</div>
		</Autocomplete.Root>
	);
}
