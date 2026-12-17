import { translate } from "@/core/i18n/translate";
import { SettingsCard } from "@/shared/ui/settings-card";
import { RunnerListView } from "./runner-list.view";

/** Settings → My agent, "Your machines": the machines your agent runs on, as the same rows /agent shows. */
export function YourMachinesCardView() {
	return (
		<SettingsCard
			wide
			title={translate("machines.title")}
			description={translate("machines.description")}
			data-testid="your-machines"
		>
			<RunnerListView />
		</SettingsCard>
	);
}
