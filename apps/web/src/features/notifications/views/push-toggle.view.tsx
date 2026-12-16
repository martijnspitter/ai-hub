import { translate } from "@/core/i18n/translate";
import { Button } from "@/shared/ui/button";
import { SettingsCard } from "@/shared/ui/settings-card";
import { usePush } from "../use-cases/use-push.use-case";

/** The opt-in for Web Push, notifications when no tab is open (Settings → Notifications). Not there when the hub sends none. */
export function PushToggleView() {
	const { viewModel, handlers } = usePush();
	if (viewModel.status === "hidden") {
		return null;
	}
	return (
		<SettingsCard
			title={translate("push.title")}
			description={
				<>
					{viewModel.status === "on" && translate("push.on")}
					{viewModel.status === "off" && translate("push.off")}
					{viewModel.status === "blocked" && translate("push.blocked")}
					{viewModel.status === "unsupported" && translate("push.unsupported")}
				</>
			}
			actions={
				<>
					{viewModel.status === "on" && (
						<Button disabled={viewModel.busy} onClick={handlers.onDisable}>
							{translate("push.turnOff")}
						</Button>
					)}
					{viewModel.status === "off" && (
						<Button disabled={viewModel.busy} onClick={handlers.onEnable}>
							{translate("push.turnOn")}
						</Button>
					)}
				</>
			}
		/>
	);
}
