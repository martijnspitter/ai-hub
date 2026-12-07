import { contextOf } from "@/core/actions/action";
import { useInjected } from "@/core/di/use-injected";
import { translate } from "@/core/i18n/translate";
import { ActionServiceToken } from "@/core/services/action.service";
import { useStopConfirmationRepository } from "../repositories/use-work.repository";

/**
 * The dialog that asks before a session or a sub-agent is stopped from the command centre (#450). It names what is
 * lost; "Stop" runs `session.stop` / `subAgent.stop`, cancelling leaves everything running.
 */
export function useStopConfirmation() {
	const actions = useInjected(ActionServiceToken);
	const confirmation = useStopConfirmationRepository();
	const close = () => void actions.runById("stop.dismiss", contextOf({ dismiss: "true" }));

	return {
		viewModel: {
			open: confirmation !== null,
			title:
				confirmation?.kind === "subAgent"
					? translate("work.stopConfirm.subAgentTitle")
					: translate("work.stopConfirm.sessionTitle"),
			description: confirmation
				? translate(
						confirmation.kind === "subAgent"
							? "work.stopConfirm.subAgentLost"
							: "work.stopConfirm.sessionLost",
						{ name: confirmation.label },
					)
				: "",
		},
		handlers: {
			onCancel: close,
			onConfirm: () => {
				if (!confirmation) {
					return;
				}
				close();
				void actions.runById(
					confirmation.kind === "subAgent" ? "subAgent.stop" : "session.stop",
					confirmation.kind === "subAgent"
						? contextOf({ swarmId: confirmation.swarmId, number: String(confirmation.number) })
						: contextOf({ sessionId: confirmation.sessionId }),
				);
			},
		},
	};
}
