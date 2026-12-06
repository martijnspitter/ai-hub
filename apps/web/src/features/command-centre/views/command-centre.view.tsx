import { Autocomplete } from "@base-ui/react/autocomplete";
import { Dialog } from "@base-ui/react/dialog";
import { translate } from "@/core/i18n/translate";
import { KeyCaps } from "@/shared/ui/key-caps";
import type {
	CommandCentreGroupViewModel,
	CommandCentreItemViewModel,
} from "../types/command-centre.types";
import { useCommandCentre } from "../use-cases/use-command-centre.use-case";

/** The command centre (`⌘K`): a search box over the actions that can run now and the places to go to. */
export function CommandCentreView() {
	const { viewModel, handlers } = useCommandCentre();
	return (
		<Dialog.Root open={viewModel.open} onOpenChange={handlers.onOpenChange}>
			<Dialog.Portal>
				<Dialog.Backdrop className="fixed inset-0 bg-scrim" />
				<Dialog.Viewport className="fixed inset-0 flex items-start justify-center overflow-hidden p-4 pt-24 max-md:p-0">
					<Dialog.Popup
						aria-label={viewModel.label}
						className="flex max-h-[min(32rem,calc(100dvh-8rem))] w-full max-w-xl flex-col overflow-hidden rounded-overlay border border-line bg-surface text-ink shadow-overlay max-md:h-(--app-height,100dvh) max-md:max-h-none max-md:max-w-none max-md:rounded-none max-md:border-0"
					>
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
							<div className="flex items-center border-line border-b">
								<Autocomplete.Input
									aria-label={translate("commandCentre.search")}
									placeholder={translate("commandCentre.placeholder")}
									className="min-w-0 flex-1 bg-transparent px-4 py-3 text-base outline-none placeholder:text-ink-muted"
								/>
								<Dialog.Close
									aria-label={translate("commandCentre.close")}
									className="sr-only max-md:not-sr-only max-md:px-4 max-md:text-accent-strong max-md:text-base"
								>
									<span className="md:hidden">{translate("common.cancel")}</span>
								</Dialog.Close>
							</div>
							<div className="min-h-0 flex-1 overflow-y-auto">
								<Autocomplete.Empty>
									<p className="px-4 py-6 text-ink-muted text-sm">
										{translate("commandCentre.empty")}
									</p>
								</Autocomplete.Empty>
								<Autocomplete.List className="py-1">
									{(group: CommandCentreGroupViewModel) => (
										<Autocomplete.Group key={group.value} items={group.items}>
											<Autocomplete.GroupLabel className="px-4 pt-2 pb-1 font-medium text-ink-muted text-xs">
												{group.label}
											</Autocomplete.GroupLabel>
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
							</div>
						</Autocomplete.Root>
					</Dialog.Popup>
				</Dialog.Viewport>
			</Dialog.Portal>
		</Dialog.Root>
	);
}
