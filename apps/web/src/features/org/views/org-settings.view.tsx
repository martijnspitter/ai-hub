import { translate } from "@/core/i18n/translate";
import { Button } from "@/shared/ui/button";
import { SettingsCard } from "@/shared/ui/settings-card";
import { useOrgSettings } from "../use-cases/use-org-settings.use-case";
import { OrgFormView } from "./org-form.view";

/** Settings → Hub → Org: the Org's name and who may join it. Admins only (the settings page says no to others). */
export function OrgSettingsView() {
	const { viewModel, handlers } = useOrgSettings();
	if (viewModel.form) {
		return <OrgFormView form={viewModel.form} handlers={handlers} />;
	}
	return (
		<SettingsCard
			wide
			title={translate("org.settings.title")}
			description={translate("org.settings.description")}
		>
			{viewModel.status === "loading" && (
				<p className="text-ink-muted">{translate("org.loading")}</p>
			)}
			{viewModel.status === "failed" && (
				<div className="flex items-center gap-3">
					<p className="text-danger">{translate("org.failed")}</p>
					<Button onClick={handlers.onRetry}>{translate("common.retry")}</Button>
				</div>
			)}
		</SettingsCard>
	);
}
