import { translate } from "@/core/i18n/translate";
import { paths } from "@/shared/lib/paths";
import { Badge } from "@/shared/ui/badge";
import { CommandLink } from "@/shared/ui/command-link";
import { useGetStartedCard } from "../use-cases/use-get-started-card.use-case";

/** The sidebar's "Get started" entry: only while the checklist is visible (not done, not dismissed), with its progress. */
export function GetStartedNavView() {
	const { viewModel } = useGetStartedCard();
	if (!viewModel.visible) {
		return null;
	}
	return (
		<CommandLink
			href={paths.getStarted}
			className="flex items-center justify-between gap-2 rounded-control px-2 py-1 text-ink-muted hover:bg-hover hover:text-ink"
			activeClassName="bg-selected font-medium text-ink"
		>
			<span>{translate("onboarding.title")}</span>
			<Badge tone="accent" aria-label={viewModel.progress}>
				{viewModel.shortProgress}
			</Badge>
		</CommandLink>
	);
}
