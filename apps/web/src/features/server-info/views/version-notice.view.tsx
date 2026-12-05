import { Button } from "@/shared/ui/button";
import { Dialog } from "@/shared/ui/dialog";
import { Toast } from "@/shared/ui/toast";
import { useVersionNotice } from "../use-cases/use-version-notice.use-case";

/**
 * A new hub version: a quiet toast (an `li`, so render it inside the toast region) with Reload, or, when the page can
 * no longer talk to the hub, a notice that blocks the page until it is reloaded.
 */
export function VersionNoticeView() {
	const { viewModel, handlers } = useVersionNotice();
	if (viewModel.kind === "none") {
		return null;
	}
	const reload = (
		<Button variant="primary" onClick={handlers.onReload}>
			{viewModel.reloadLabel}
		</Button>
	);
	if (viewModel.kind === "incompatible") {
		return (
			<Dialog
				open
				onOpenChange={() => undefined}
				title={viewModel.title}
				description={viewModel.description}
				footer={reload}
			/>
		);
	}
	return (
		<li>
			<Toast
				title={viewModel.title}
				hint={viewModel.description}
				action={{ label: viewModel.reloadLabel, onAction: handlers.onReload }}
			/>
		</li>
	);
}
