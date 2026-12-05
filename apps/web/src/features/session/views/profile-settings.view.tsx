import { translate } from "@/core/i18n/translate";
import { Avatar } from "@/shared/ui/avatar";
import { useProfileSettings } from "../use-cases/use-profile-settings.use-case";

/** Settings → Profile: name, handle, email and avatar. */
export function ProfileSettingsView() {
	const { viewModel } = useProfileSettings();
	if (!viewModel.signedIn) {
		return null;
	}
	return (
		<section aria-label={translate("session.profile")} className="flex items-center gap-4">
			<Avatar shape="round" initials={viewModel.initials} className="size-12 text-lg" />
			<dl className="grid grid-cols-[auto_1fr] gap-x-4 gap-y-1 text-sm">
				<dt className="text-ink-muted">{translate("session.profile.name")}</dt>
				<dd className="font-medium">{viewModel.name}</dd>
				<dt className="text-ink-muted">{translate("session.profile.handle")}</dt>
				<dd>{viewModel.handle}</dd>
				<dt className="text-ink-muted">{translate("session.profile.email")}</dt>
				<dd>{viewModel.email}</dd>
			</dl>
		</section>
	);
}
