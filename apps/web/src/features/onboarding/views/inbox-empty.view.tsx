import { translate } from "@/core/i18n/translate";
import { useOnboardingHint } from "../use-cases/use-onboarding-hint.use-case";

/** An empty inbox: on day one it explains what lands here; after that it is inbox zero. */
export function InboxEmptyView() {
	const { viewModel } = useOnboardingHint();
	return (
		<p className="text-ink-muted">
			{translate(viewModel.dayOne ? "inbox.empty.new" : "inbox.empty")}
		</p>
	);
}
