import { Dialog } from "@base-ui/react/dialog";
import { translate } from "@/core/i18n/translate";
import { cx } from "@/shared/lib/cx";
import { useCommandCentre } from "../use-cases/use-command-centre.use-case";
import { CommandCentreRootView } from "./command-centre-root.view";
import { CommandViewBodyView } from "./command-view-body.view";

/**
 * The command centre (`⌘K`): one window with a navigation stack (#403). At the root it searches the actions that can run
 * now and the places to go to; a command that needs a list of its own pushes a view into the same window.
 */
export function CommandCentreView() {
	const { viewModel, handlers } = useCommandCentre();
	return (
		<Dialog.Root
			open={viewModel.open}
			onOpenChange={(next, details) => handlers.onOpenChange(next, details.reason)}
		>
			<Dialog.Portal>
				<Dialog.Backdrop className="fixed inset-0 bg-scrim" />
				<Dialog.Viewport className="fixed inset-0 flex items-start justify-center overflow-hidden p-4 pt-24 max-md:p-0">
					<Dialog.Popup
						aria-label={translate("commandCentre.label")}
						initialFocus={handlers.initialFocus}
						className={cx(
							"flex max-h-[min(28rem,calc(100dvh-8rem))] w-full flex-col overflow-hidden rounded-overlay border border-line bg-surface text-ink shadow-overlay max-md:h-(--app-height,100dvh) max-md:max-h-none max-md:max-w-none max-md:rounded-none max-md:border-0",
							viewModel.wide ? "max-w-5xl" : "max-w-3xl",
						)}
					>
						{viewModel.form ? (
							<viewModel.form.Form param={viewModel.form.param} />
						) : viewModel.view ? (
							<CommandViewBodyView key={viewModel.view.id} definition={viewModel.view} />
						) : (
							<CommandCentreRootView />
						)}
					</Dialog.Popup>
				</Dialog.Viewport>
			</Dialog.Portal>
		</Dialog.Root>
	);
}
