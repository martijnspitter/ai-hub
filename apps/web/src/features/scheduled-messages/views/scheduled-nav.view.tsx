import { translate } from "@/core/i18n/translate";
import { paths } from "@/shared/lib/paths";
import { Badge } from "@/shared/ui/badge";
import { CommandLink } from "@/shared/ui/command-link";
import { Icon } from "@/shared/ui/icon";
import { NavRow, navRowControl } from "@/shared/ui/nav-row";
import { useScheduledNav } from "../use-cases/use-scheduled-nav.use-case";

/** The sidebar's link to the Scheduled list, under the inbox, there only while something is scheduled (#309). */
export function ScheduledNavView() {
	const { viewModel } = useScheduledNav();
	if (!viewModel.visible) {
		return null;
	}
	return (
		<NavRow level={0} lead={<Icon name="waiting" />}>
			<CommandLink href={paths.scheduled} className={navRowControl}>
				{translate("nav.scheduled")}
				<Badge tone="neutral" aria-label={translate("scheduled.countLabel")}>
					{viewModel.count}
				</Badge>
			</CommandLink>
		</NavRow>
	);
}
