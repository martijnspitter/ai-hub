import { translate } from "@/core/i18n/translate";
import { Avatar } from "@/shared/ui/avatar";
import { Button } from "@/shared/ui/button";
import { Input } from "@/shared/ui/input";
import { SettingsCard } from "@/shared/ui/settings-card";
import { useProfileSettings } from "../use-cases/use-profile-settings.use-case";

/** Settings → Profile: your display name (editable), your handle (fixed), email and avatar. */
export function ProfileSettingsView() {
	const { viewModel, handlers } = useProfileSettings();
	if (!viewModel.signedIn) {
		return null;
	}
	return (
		<SettingsCard title={translate("session.profile")}>
			<div className="flex items-center gap-4">
				<Avatar shape="round" initials={viewModel.initials} className="size-12 text-lg" />
				<dl className="grid grid-cols-[auto_1fr] gap-x-4 gap-y-1 text-sm">
					<dt className="text-ink-muted">{translate("session.profile.name")}</dt>
					<dd className="font-medium">{viewModel.name}</dd>
					<dt className="text-ink-muted">{translate("session.profile.handle")}</dt>
					<dd>{viewModel.handle}</dd>
					<dt className="text-ink-muted">{translate("session.profile.email")}</dt>
					<dd>{viewModel.email}</dd>
				</dl>
			</div>
			<form className="flex flex-col gap-3" onSubmit={handlers.onSubmit}>
				<label className="flex flex-col gap-1 text-sm">
					<span className="font-medium">{translate("session.profile.nameLabel")}</span>
					<Input
						type="text"
						name="display_name"
						maxLength={80}
						value={viewModel.typedName}
						aria-invalid={viewModel.problem !== null}
						onChange={handlers.onNameChange}
					/>
					{viewModel.problem ? (
						<span role="alert" className="text-danger text-xs">
							{viewModel.problem}
						</span>
					) : (
						<span className="text-ink-muted text-xs">{translate("session.profile.nameHint")}</span>
					)}
				</label>
				<p className="text-ink-muted text-xs">{translate("session.profile.handleFixed")}</p>
				<Button type="submit" variant="primary" disabled={!viewModel.canSave}>
					{viewModel.saving
						? translate("session.profile.saving")
						: translate("session.profile.save")}
				</Button>
			</form>
		</SettingsCard>
	);
}
