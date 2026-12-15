import { Dialog } from "@/shared/ui/dialog";
import { useNewThreadDialog } from "../use-cases/use-new-thread-dialog.use-case";
import { NewThreadLiveFormView } from "./new-thread-live-form.view";

/**
 * The New thread form of a channel (#769) in its dialog; on a phone the usual sheet, with the buttons pinned under the
 * fields. Open from the header's button, `C` or a command of `⌘K`; closing it keeps what was typed.
 */
export function NewThreadDialogView({ channel }: { channel: string }) {
	const { viewModel, handlers } = useNewThreadDialog(channel);
	return (
		<Dialog
			open={viewModel.open}
			onOpenChange={handlers.onOpenChange}
			title={viewModel.title}
			description={viewModel.description}
			placement={viewModel.sheet ? "sheet" : "center"}
			size="wide"
			closeLabel={viewModel.closeLabel}
		>
			{viewModel.sheet && (
				<header className="flex flex-col gap-0.5 pr-14 pl-4">
					<h2 className="font-semibold text-base">{viewModel.title}</h2>
					<p className="text-ink-muted text-sm">{viewModel.description}</p>
				</header>
			)}
			{viewModel.open && <NewThreadLiveFormView channel={channel} narrow={viewModel.sheet} />}
		</Dialog>
	);
}
