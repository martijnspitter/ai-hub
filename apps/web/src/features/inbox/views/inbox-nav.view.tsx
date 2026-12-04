import { translate } from "@/core/i18n/translate";
import { paths } from "@/shared/lib/paths";
import { Badge } from "@/shared/ui/badge";
import { CommandLink } from "@/shared/ui/command-link";
import { Icon } from "@/shared/ui/icon";
import { useInboxNav } from "../use-cases/use-inbox-nav.use-case";

/** The sidebar's link to the inbox, with the number of items that need you. */
export function InboxNavView() {
	const { viewModel } = useInboxNav();
	return (
		<CommandLink
			href={paths.inbox}
			className="flex items-center justify-between rounded-control px-2 py-1 text-ink-muted hover:bg-hover hover:text-ink"
			activeClassName="bg-selected font-medium text-ink"
		>
			<span className="flex items-center gap-2">
				<Icon name="inbox" />
				{translate("nav.inbox")}
			</span>
			{viewModel.hasItems && (
				<Badge tone="accent" aria-label={translate("inbox.countLabel")}>
					{viewModel.count}
				</Badge>
			)}
		</CommandLink>
	);
}
