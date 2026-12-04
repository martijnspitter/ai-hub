import { translate } from "@/core/i18n/translate";
import { paths } from "@/shared/lib/paths";
import { Badge } from "@/shared/ui/badge";
import { CommandLink } from "@/shared/ui/command-link";
import { useInboxNav } from "../use-cases/use-inbox-nav.use-case";

/** The sidebar's link to the inbox, with the number of items that need you. */
export function InboxNavView() {
	const { viewModel } = useInboxNav();
	return (
		<CommandLink
			href={paths.inbox}
			className="flex items-center justify-between rounded-control px-3 py-1.5 text-ink-muted text-sm hover:bg-surface-sunken hover:text-ink"
			activeClassName="bg-accent-soft font-medium text-ink"
		>
			{translate("nav.inbox")}
			{viewModel.hasItems && (
				<Badge tone="accent" aria-label={translate("inbox.countLabel")}>
					{viewModel.count}
				</Badge>
			)}
		</CommandLink>
	);
}
