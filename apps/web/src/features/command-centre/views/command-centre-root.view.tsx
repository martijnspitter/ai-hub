import { Autocomplete } from "@base-ui/react/autocomplete";
import { translate } from "@/core/i18n/translate";
import { KeyCaps } from "@/shared/ui/key-caps";
import { ScrollArea } from "@/shared/ui/scroll-area";
import type {
	CommandCentreGroupViewModel,
	CommandCentreItemViewModel,
} from "../types/command-centre.types";
import { useCommandCentreRoot } from "../use-cases/use-command-centre-root.use-case";
import { CommandCentreBarView } from "./command-centre-bar.view";

/** The root of the command centre: a search box over the actions that can run now and the places to go to. */
export function CommandCentreRootView() {
	const { viewModel, handlers } = useCommandCentreRoot();
	return (
		<Autocomplete.Root
			open
			inline
			items={viewModel.groups}
			filter={null}
			value={viewModel.query}
			onValueChange={(value, details) => {
				// Choosing an item runs it; it must not rewrite the search on its way.
				if (details.reason !== "item-press") {
					handlers.onQueryChange(value);
				}
			}}
			itemToStringValue={(item: CommandCentreItemViewModel) => item.label}
			autoHighlight="always"
			keepHighlight
		>
			<CommandCentreBarView
				breadcrumb={null}
				placeholder={translate("commandCentre.placeholder")}
			/>
			<ScrollArea className="flex-1">
				<Autocomplete.Empty>
					<p className="px-4 py-6 text-ink-muted text-sm">{translate("commandCentre.empty")}</p>
				</Autocomplete.Empty>
				<Autocomplete.List className="py-1">
					{(group: CommandCentreGroupViewModel) => (
						<Autocomplete.Group key={group.value} items={group.items}>
							{group.label !== "" && (
								<Autocomplete.GroupLabel className="px-4 pt-2 pb-1 font-medium text-ink-muted text-xs">
									{group.label}
								</Autocomplete.GroupLabel>
							)}
							<Autocomplete.Collection>
								{(item: CommandCentreItemViewModel) => (
									<Autocomplete.Item
										key={item.id}
										value={item}
										onClick={() => handlers.onRun(item.id)}
										className="flex cursor-default items-center justify-between gap-3 px-4 py-2 text-sm outline-none max-md:min-h-12 data-highlighted:bg-selected"
									>
										<span className="flex min-w-0 flex-col">
											<span className="truncate">{item.label}</span>
											{item.hint !== "" && (
												<span className="truncate text-ink-muted text-xs">{item.hint}</span>
											)}
										</span>
										{item.keys.length > 0 && (
											<span className="max-md:hidden pointer-coarse:hidden">
												<KeyCaps keys={item.keys} />
											</span>
										)}
									</Autocomplete.Item>
								)}
							</Autocomplete.Collection>
						</Autocomplete.Group>
					)}
				</Autocomplete.List>
			</ScrollArea>
		</Autocomplete.Root>
	);
}
