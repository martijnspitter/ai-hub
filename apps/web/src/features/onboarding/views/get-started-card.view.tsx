import { translate } from "@/core/i18n/translate";
import { paths } from "@/shared/lib/paths";
import { Button } from "@/shared/ui/button";
import { CommandLink } from "@/shared/ui/command-link";
import { useGetStartedCard } from "../use-cases/use-get-started-card.use-case";

/**
 * The entry point to the checklist while it is visible: a card with the progress and the next step. Render it where
 * the entry point should be (today the home page); the checklist itself lives at `/get-started`.
 */
export function GetStartedCardView() {
	const { viewModel } = useGetStartedCard();
	if (!viewModel.visible) {
		return null;
	}
	return (
		<section
			aria-label={translate("onboarding.title")}
			className="flex flex-wrap items-center justify-between gap-3 rounded-panel border border-line bg-accent-soft p-3"
		>
			<div className="flex flex-col gap-0.5">
				<h2 className="font-semibold">{translate("onboarding.title")}</h2>
				<p className="text-sm">{viewModel.progress}</p>
				{viewModel.next && <p className="text-ink-muted text-sm">{viewModel.next}</p>}
			</div>
			<Button asChild variant="primary">
				<CommandLink href={paths.getStarted}>{translate("onboarding.card.open")}</CommandLink>
			</Button>
		</section>
	);
}
