import { translate } from "@/core/i18n/translate";
import { YourMachinesCardView } from "@/features/agent";
import { AuditLogView } from "@/features/audit";
import { ConnectionsView } from "@/features/connections";
import { HubCommandsSettingsView } from "@/features/hub-commands";
import { MembersView } from "@/features/members";
import { NotificationsToggleView, PushToggleView } from "@/features/notifications";
import { OrgSettingsView } from "@/features/org";
import { PlacementsView } from "@/features/placements";
import { AgentProfileEditorView } from "@/features/profiles";
import { ReposSettingsView } from "@/features/repos";
import { ServerInfoView } from "@/features/server-info";
import { ProfileSettingsView } from "@/features/session";
import { SwarmSettingsView } from "@/features/swarms";
import { ThemePickerView } from "@/features/theme";
import { AgentUsageView } from "@/features/usage";
import { paths } from "@/shared/lib/paths";
import { CommandLink } from "@/shared/ui/command-link";
import { SettingsPage } from "@/shared/ui/settings-page";
import { useSettingsSection } from "../use-cases/use-settings-section.use-case";

/** One page of Settings (`/settings/<tab>`): its title and what it holds. */
export function SettingsSectionView({ tab }: { tab: string }) {
	const { viewModel } = useSettingsSection(tab);
	return (
		<SettingsPage title={viewModel.title} description={viewModel.description}>
			{viewModel.status === "ready" && viewModel.section === "profile" && <ProfileSettingsView />}
			{viewModel.status === "ready" && viewModel.section === "appearance" && <ThemePickerView />}
			{viewModel.status === "ready" && viewModel.section === "notifications" && (
				<>
					<NotificationsToggleView />
					<PushToggleView />
				</>
			)}
			{viewModel.status === "ready" && viewModel.section === "agent" && (
				<>
					<AgentProfileEditorView />
					<SwarmSettingsView />
					<YourMachinesCardView />
					<PlacementsView />
					<AgentUsageView />
				</>
			)}
			{viewModel.status === "ready" && viewModel.section === "repos" && <ReposSettingsView />}
			{viewModel.status === "ready" && viewModel.section === "commands" && (
				<HubCommandsSettingsView />
			)}
			{viewModel.status === "ready" && viewModel.section === "org" && <OrgSettingsView />}
			{viewModel.status === "ready" && viewModel.section === "members" && <MembersView />}
			{viewModel.status === "ready" && viewModel.section === "connections" && <ConnectionsView />}
			{viewModel.status === "ready" && viewModel.section === "about" && <ServerInfoView />}
			{viewModel.status === "ready" && viewModel.section === "audit" && <AuditLogView />}
			{viewModel.status !== "ready" && (
				<CommandLink
					href={paths.settings("profile")}
					className="col-span-full text-accent-strong text-sm hover:underline"
				>
					{translate("settings.unknown.link")}
				</CommandLink>
			)}
		</SettingsPage>
	);
}
