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
				<Dialog.Backdrop className="fixed inset-0 bg-ink/30" />
				<Dialog.Viewport className="fixed inset-0 flex items-start justify-center overflow-hidden p-4 pt-24">
					<Dialog.Popup
						aria-label={viewModel.label}
						className="flex max-h-[min(32rem,calc(100dvh-8rem))] w-full max-w-xl flex-col overflow-hidden rounded-panel border border-line bg-surface text-ink shadow-panel"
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
							<Autocomplete.Input
								aria-label={translate("commandCentre.search")}
								placeholder={translate("commandCentre.placeholder")}
								className="border-line border-b bg-transparent px-4 py-3 text-base outline-none placeholder:text-ink-muted"
							/>
							<Dialog.Close className="sr-only">{translate("commandCentre.close")}</Dialog.Close>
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
														className="flex cursor-default items-center justify-between gap-3 px-4 py-2 text-sm outline-none data-highlighted:bg-accent-soft"
													>
														<span className="flex min-w-0 flex-col">
															<span className="truncate">{item.label}</span>
															{item.hint !== "" && (
																<span className="truncate text-ink-muted text-xs">{item.hint}</span>
															)}
														</span>
														{item.keys.length > 0 && <KeyCaps keys={item.keys} />}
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
