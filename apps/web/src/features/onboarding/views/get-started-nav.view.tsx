import { translate } from "@/core/i18n/translate";
import { paths } from "@/shared/lib/paths";
import { Badge } from "@/shared/ui/badge";
import { CommandLink } from "@/shared/ui/command-link";
import { NavRow, navRowControl } from "@/shared/ui/nav-row";
import { useGetStartedCard } from "../use-cases/use-get-started-card.use-case";

/** The sidebar's "Get started" entry: only while the checklist is visible (not done, not dismissed), with its progress. */
export function GetStartedNavView() {
	const { viewModel } = useGetStartedCard();
	if (!viewModel.visible) {
		return null;
	}
	return (
		<NavRow level={0}>
			<CommandLink href={paths.getStarted} className={navRowControl}>
				{translate("onboarding.title")}
				<Badge tone="accent" aria-label={viewModel.progress}>
					{viewModel.shortProgress}
				</Badge>
			</CommandLink>
		</NavRow>
	);
}
