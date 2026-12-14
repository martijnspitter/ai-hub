import { translate } from "@/core/i18n/translate";
import { AuditLogView } from "@/features/audit";
import { ConnectionsView } from "@/features/connections";
import { HubCommandsSettingsView } from "@/features/hub-commands";
import { MembersView } from "@/features/members";
import { NotificationsToggleView, PushToggleView } from "@/features/notifications";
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
import { useSettingsSection } from "../use-cases/use-settings-section.use-case";

/** One page of Settings (`/settings/<tab>`): its title and what it holds. */
export function SettingsSectionView({ tab }: { tab: string }) {
	const { viewModel } = useSettingsSection(tab);
	return (
		<div className="flex max-w-3xl flex-col gap-6">
			<header className="flex flex-col gap-1">
				<h1 className="font-semibold text-2xl">{viewModel.title}</h1>
				<p className="text-ink-muted text-sm">{viewModel.description}</p>
			</header>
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
					<SwarmSettingsView embedded />
					<PlacementsView />
					<AgentUsageView />
				</>
			)}
			{viewModel.status === "ready" && viewModel.section === "repos" && <ReposSettingsView />}
			{viewModel.status === "ready" && viewModel.section === "commands" && (
				<HubCommandsSettingsView />
			)}
			{viewModel.status === "ready" && viewModel.section === "members" && <MembersView />}
			{viewModel.status === "ready" && viewModel.section === "connections" && <ConnectionsView />}
			{viewModel.status === "ready" && viewModel.section === "about" && (
				<div className="max-w-md">
					<ServerInfoView />
				</div>
			)}
			{viewModel.status === "ready" && viewModel.section === "audit" && <AuditLogView />}
			{viewModel.status !== "ready" && (
				<CommandLink
					href={paths.settings("profile")}
					className="text-accent-strong text-sm hover:underline"
				>
					{translate("settings.unknown.link")}
				</CommandLink>
			)}
		</div>
	);
}
