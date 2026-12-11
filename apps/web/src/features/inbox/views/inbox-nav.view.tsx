import { translate } from "@/core/i18n/translate";
import { paths } from "@/shared/lib/paths";
import { Badge } from "@/shared/ui/badge";
import { CommandLink } from "@/shared/ui/command-link";
import { Icon } from "@/shared/ui/icon";
import { NavRow, navRowControl } from "@/shared/ui/nav-row";
import { useInboxNav } from "../use-cases/use-inbox-nav.use-case";

/** The sidebar's link to the inbox, with the number of items that need you. */
export function InboxNavView() {
	const { viewModel } = useInboxNav();
	return (
		<NavRow level={0} lead={<Icon name="inbox" />}>
			<CommandLink href={paths.inbox} className={navRowControl}>
				{translate("nav.inbox")}
				{viewModel.hasItems && (
					<Badge tone="accent" aria-label={translate("inbox.countLabel")}>
						{viewModel.count}
					</Badge>
				)}
			</CommandLink>
		</NavRow>
	);
}
