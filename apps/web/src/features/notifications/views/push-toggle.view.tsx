import { translate } from "@/core/i18n/translate";
import { Button } from "@/shared/ui/button";
import { usePush } from "../use-cases/use-push.use-case";

/** The opt-in for Web Push, notifications when no tab is open (Settings → Notifications). Not there when the hub sends none. */
export function PushToggleView() {
	const { viewModel, handlers } = usePush();
	if (viewModel.status === "hidden") {
		return null;
	}
	return (
		<section aria-labelledby="push-title" className="flex flex-col gap-1 text-sm">
			<div className="flex items-center justify-between gap-2">
				<h2 id="push-title" className="font-medium">
					{translate("push.title")}
				</h2>
				{viewModel.status === "on" && (
					<Button
						variant="ghost"
						className="px-2 py-0.5 text-xs"
						disabled={viewModel.busy}
						onClick={handlers.onDisable}
					>
						{translate("push.turnOff")}
					</Button>
				)}
				{viewModel.status === "off" && (
					<Button
						variant="ghost"
						className="px-2 py-0.5 text-xs"
						disabled={viewModel.busy}
						onClick={handlers.onEnable}
					>
						{translate("push.turnOn")}
					</Button>
				)}
			</div>
			<p className="text-ink-muted text-xs">
				{viewModel.status === "on" && translate("push.on")}
				{viewModel.status === "off" && translate("push.off")}
				{viewModel.status === "blocked" && translate("push.blocked")}
				{viewModel.status === "unsupported" && translate("push.unsupported")}
			</p>
		</section>
	);
}
