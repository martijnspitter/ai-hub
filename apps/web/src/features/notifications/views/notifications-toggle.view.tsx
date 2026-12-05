import { translate } from "@/core/i18n/translate";
import { Button } from "@/shared/ui/button";
import { useNotifications } from "../use-cases/use-notifications.use-case";

/** The opt-in for browser notifications (Settings → Notifications). */
export function NotificationsToggleView() {
	const { viewModel, handlers } = useNotifications();
	if (viewModel.status === "unsupported") {
		return <p className="text-ink-muted text-sm">{translate("notifications.unsupported")}</p>;
	}
	return (
		<section aria-labelledby="notifications-title" className="flex flex-col gap-1 text-sm">
			<div className="flex items-center justify-between gap-2">
				<h2 id="notifications-title" className="font-medium">
					{translate("notifications.title")}
				</h2>
				{viewModel.status === "on" && (
					<Button variant="ghost" className="px-2 py-0.5 text-xs" onClick={handlers.onDisable}>
						{translate("notifications.turnOff")}
					</Button>
				)}
				{viewModel.status === "off" && (
					<Button variant="ghost" className="px-2 py-0.5 text-xs" onClick={handlers.onEnable}>
						{translate("notifications.turnOn")}
					</Button>
				)}
			</div>
			<p className="text-ink-muted text-xs">
				{viewModel.status === "on" && translate("notifications.on")}
				{viewModel.status === "off" && translate("notifications.off")}
				{viewModel.status === "blocked" && translate("notifications.blocked")}
			</p>
		</section>
	);
}
