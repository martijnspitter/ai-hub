import { translate } from "@/core/i18n/translate";
import { Badge } from "@/shared/ui/badge";
import { useServerInfo } from "../use-cases/use-server-info.use-case";

export function ServerInfoView() {
	const { viewModel } = useServerInfo();
	return (
		<section aria-labelledby="server-info-title" className="flex flex-col gap-1 text-xs">
			<h2 id="server-info-title" className="font-semibold text-ink-muted uppercase tracking-wide">
				{translate("serverInfo.title")}
			</h2>
			{viewModel.status === "loading" && (
				<p className="text-ink-muted">{translate("serverInfo.loading")}</p>
			)}
			{viewModel.status === "failed" && (
				<p className="text-danger">{translate("serverInfo.failed")}</p>
			)}
			{viewModel.status === "ready" && (
				<div className="flex flex-wrap items-center gap-1.5 text-ink-muted">
					<span>{viewModel.version}</span>
					<span>{viewModel.apiVersion}</span>
					{viewModel.devMode && <Badge tone="warning">{translate("serverInfo.devMode")}</Badge>}
				</div>
			)}
		</section>
	);
}
