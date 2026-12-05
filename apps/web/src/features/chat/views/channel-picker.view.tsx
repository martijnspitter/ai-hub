import { translate } from "@/core/i18n/translate";
import { Badge } from "@/shared/ui/badge";
import { Dialog } from "@/shared/ui/dialog";
import { Input } from "@/shared/ui/input";
import { List, ListRow, ListRowContent } from "@/shared/ui/list";
import { useChannelPicker } from "../use-cases/use-channel-picker.use-case";

/** The "+" dialog: browse and join channels you are not in, or create one. Open only while the sidebar's picker says so. */
export function ChannelPickerView() {
	const { viewModel, handlers } = useChannelPicker();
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
					aria-label={translate("channels.picker.search")}
					placeholder={translate("channels.picker.placeholder")}
					value={viewModel.query}
					onChange={handlers.onQueryChange}
				/>
				{viewModel.isEmpty ? (
					<p className="px-1 py-4 text-ink-muted text-sm">{viewModel.emptyText}</p>
				) : (
					<List aria-label={translate("channels.picker.list")} className="max-h-72 overflow-y-auto">
						{viewModel.rows.map((row) => (
							<ListRow
								key={row.id}
								selected={row.id === viewModel.selectedId}
								onSelect={() => handlers.onSelect(row.id)}
							>
								<button
									type="button"
									disabled={viewModel.working}
									onClick={() => handlers.onPick(row.id)}
									className="block w-full rounded-control text-left outline-none"
								>
									<ListRowContent
										title={row.label}
										subtitle={row.detail}
										meta={
											row.kind === "create" ? (
												<Badge tone="accent">{translate("channels.picker.new")}</Badge>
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
