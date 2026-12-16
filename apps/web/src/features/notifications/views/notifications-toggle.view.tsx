import { translate } from "@/core/i18n/translate";
import { Button } from "@/shared/ui/button";
import { SettingsCard } from "@/shared/ui/settings-card";
import { useNotifications } from "../use-cases/use-notifications.use-case";

/** The opt-in for browser notifications (Settings → Notifications). */
export function NotificationsToggleView() {
	const { viewModel, handlers } = useNotifications();
	if (viewModel.status === "unsupported") {
		return (
			<SettingsCard
				title={translate("notifications.title")}
				description={translate("notifications.unsupported")}
			/>
		);
	}
	return (
		<SettingsCard
			title={translate("notifications.title")}
			description={
				<>
					{viewModel.status === "on" && translate("notifications.on")}
					{viewModel.status === "off" && translate("notifications.off")}
					{viewModel.status === "blocked" && translate("notifications.blocked")}
				</>
			}
			actions={
				<>
					{viewModel.status === "on" && (
						<Button onClick={handlers.onDisable}>{translate("notifications.turnOff")}</Button>
					)}
					{viewModel.status === "off" && (
						<Button onClick={handlers.onEnable}>{translate("notifications.turnOn")}</Button>
					)}
				</>
			}
		/>
	);
}
