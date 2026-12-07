import { translate } from "@/core/i18n/translate";
import { Button } from "@/shared/ui/button";
import { Dialog } from "@/shared/ui/dialog";
import { useStopConfirmation } from "../use-cases/use-stop-confirmation.use-case";

/** Asks before a session or a sub-agent chosen in the command centre is stopped (#450). Mounted once, in the app shell. */
export function StopConfirmationView() {
	const { viewModel, handlers } = useStopConfirmation();
	return (
		<Dialog
			open={viewModel.open}
			onOpenChange={(open) => {
				if (!open) {
					handlers.onCancel();
				}
			}}
			title={viewModel.title}
			description={viewModel.description}
			footer={
				<>
					<Button onClick={handlers.onCancel}>{translate("work.stopConfirm.cancel")}</Button>
					<Button variant="primary" onClick={handlers.onConfirm}>
						{translate("work.stopConfirm.confirm")}
					</Button>
				</>
			}
		/>
	);
}
