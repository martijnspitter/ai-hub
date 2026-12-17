import { translate } from "@/core/i18n/translate";
import { CommandView } from "@/features/machines";
import { Badge } from "@/shared/ui/badge";
import { SettingsCard } from "@/shared/ui/settings-card";
import { useServerInfo } from "../use-cases/use-server-info.use-case";

export function ServerInfoView() {
	const { viewModel } = useServerInfo();
	return (
		<SettingsCard title={translate("serverInfo.title")}>
			{viewModel.status === "loading" && (
				<p className="text-ink-muted text-sm">{translate("serverInfo.loading")}</p>
			)}
			{viewModel.status === "failed" && (
				<p className="text-danger text-sm">{translate("serverInfo.failed")}</p>
			)}
			{viewModel.status === "ready" && (
				<>
					<div className="flex flex-wrap items-center gap-2 text-ink-muted text-sm">
						<span>{viewModel.version}</span>
						<span>{viewModel.apiVersion}</span>
						{viewModel.devMode && <Badge tone="warning">{translate("serverInfo.devMode")}</Badge>}
					</div>
					{viewModel.noInstaller && (
						<p className="text-ink-muted text-sm">{viewModel.noInstaller}</p>
					)}
					{viewModel.install && (
						<CommandView label={viewModel.install.label} command={viewModel.install.command} />
					)}
				</>
			)}
		</SettingsCard>
	);
}
