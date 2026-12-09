import { translate } from "@/core/i18n/translate";
import { IconButton } from "@/shared/ui/icon-button";
import { useReferenceActions } from "../use-cases/use-reference-actions.use-case";

/** The thread header's "Link a Linear issue": opens the command centre, where a key or URL is pasted (#643). */
export function LinkIssueButtonView({ threadId }: { threadId: string }) {
	const { onChooseLink } = useReferenceActions(threadId);
	return (
		<IconButton
			icon="link"
			label={translate("linear.link.action")}
			hint={translate("linear.link.hint")}
			onClick={onChooseLink}
		/>
	);
}
