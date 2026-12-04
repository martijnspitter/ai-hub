import { translate } from "@/core/i18n/translate";
import { paths } from "@/shared/lib/paths";
import { Button } from "@/shared/ui/button";
import { CommandLink } from "@/shared/ui/command-link";
import { useOnboardingHint } from "../use-cases/use-onboarding-hint.use-case";

/**
 * What "Me & my agent" says before the first message: whether your agent can answer yet, and when it can't, where to
 * connect a machine.
 */
export function SelfChatEmptyView() {
	const { viewModel } = useOnboardingHint();
	if (viewModel.runnerConnected) {
		return <p className="text-ink-muted">{translate("chat.empty.agent")}</p>;
	}
	return (
		<div className="flex flex-col items-start gap-2">
			<p className="text-ink-muted">{translate("chat.empty.noRunner")}</p>
			<Button asChild variant="primary">
				<CommandLink href={paths.getStarted}>{translate("onboarding.connectMachine")}</CommandLink>
			</Button>
		</div>
	);
}
