import { Dialog } from "@base-ui/react/dialog";
import { translate } from "@/core/i18n/translate";
import { KeyCaps } from "@/shared/ui/key-caps";
import { ScrollArea } from "@/shared/ui/scroll-area";
import { useKeyboardHelp } from "../use-cases/use-keyboard-help.use-case";

/** Every action and its keys (`?`). */
export function KeyboardHelpView() {
	const { viewModel, handlers } = useKeyboardHelp();
	return (
		<Dialog.Root open={viewModel.open} onOpenChange={handlers.onOpenChange}>
			<Dialog.Portal>
				<Dialog.Backdrop className="fixed inset-0 bg-scrim" />
				<Dialog.Viewport className="fixed inset-0 flex items-start justify-center overflow-clip p-4 pt-16">
					<Dialog.Popup className="flex max-h-full w-full max-w-lg flex-col gap-4 rounded-overlay border border-line bg-surface p-5 text-ink shadow-overlay">
						<header className="flex flex-col gap-1">
							<Dialog.Title className="font-semibold text-lg">
								{translate("keyboard.help.title")}
							</Dialog.Title>
							<Dialog.Description className="text-ink-muted text-sm">
								{translate("keyboard.help.description")}
							</Dialog.Description>
						</header>
						{/* The title and Close stay; the actions scroll between them (#754). */}
						<ScrollArea viewportClassName="flex flex-col gap-4">
							{viewModel.sections.map((section) => (
								<section
									key={section.group}
									aria-label={section.label}
									className="flex flex-col gap-1"
								>
									<h3 className="font-medium text-ink-muted text-sm">{section.label}</h3>
									<ul className="flex flex-col">
										{section.rows.map((row) => (
											<li
												key={row.id}
												className="flex items-center justify-between gap-3 border-line border-t py-1.5 text-sm first:border-t-0"
											>
												<span className="flex flex-col">
													{row.label}
													{row.where !== "" && (
														<span className="text-ink-muted text-xs">{row.where}</span>
													)}
												</span>
												{row.keys.length > 0 ? (
													<KeyCaps keys={row.keys} />
												) : (
													<span className="text-ink-muted text-xs">
														{translate("keyboard.help.none")}
													</span>
												)}
											</li>
										))}
									</ul>
								</section>
							))}
						</ScrollArea>
						<Dialog.Close className="self-end rounded-control border border-line px-3 py-1.5 text-sm hover:bg-hover">
							{translate("keyboard.help.close")}
						</Dialog.Close>
					</Dialog.Popup>
				</Dialog.Viewport>
			</Dialog.Portal>
		</Dialog.Root>
	);
}
