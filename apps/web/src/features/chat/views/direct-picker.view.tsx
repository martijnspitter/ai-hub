import { translate } from "@/core/i18n/translate";
import { Badge } from "@/shared/ui/badge";
import { Dialog } from "@/shared/ui/dialog";
import { Input } from "@/shared/ui/input";
import { List, ListRow, ListRowContent } from "@/shared/ui/list";
import { useDirectPicker } from "../use-cases/use-direct-picker.use-case";

/** The "New" dialog: search people and agents, pick one to talk to. Open only while the sidebar's picker says so. */
export function DirectPickerView() {
	const { viewModel, handlers } = useDirectPicker();
	return (
		<Dialog
			open
			onOpenChange={(open) => !open && handlers.onClose()}
			title={viewModel.title}
			description={viewModel.description}
		>
			{/* biome-ignore lint/a11y/noStaticElementInteractions: key handling for the rows inside the dialog */}
			<div className="flex flex-col gap-2" onKeyDown={handlers.onKeyDown} role="presentation">
				<Input
					aria-label={translate("chat.picker.search")}
					placeholder={translate("chat.picker.placeholder")}
					value={viewModel.query}
					onChange={handlers.onQueryChange}
				/>
				{viewModel.isEmpty ? (
					<p className="px-1 py-4 text-ink-muted text-sm">{translate("chat.picker.empty")}</p>
				) : (
					<List aria-label={translate("chat.picker.list")} className="max-h-72 overflow-y-auto">
						{viewModel.rows.map((row) => (
							<ListRow
								key={row.id}
								selected={row.id === viewModel.selectedId}
								onSelect={() => handlers.onSelect(row.id)}
							>
								<button
									type="button"
									disabled={viewModel.starting}
									onClick={() => handlers.onPick(row.handle)}
									className="block w-full rounded-control text-left outline-none"
								>
									<ListRowContent
										title={row.label}
										subtitle={translate("actor.handle", { handle: row.handle })}
										meta={
											row.kind === "agent" ? (
												<Badge>{translate("chat.picker.agent")}</Badge>
											) : undefined
										}
									/>
								</button>
							</ListRow>
						))}
					</List>
				)}
			</div>
		</Dialog>
	);
}
