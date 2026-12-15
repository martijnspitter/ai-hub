import { markdownLabels } from "@/core/i18n/markdown-labels";
import { translate } from "@/core/i18n/translate";
import { ResultFrameView, ResultLayoutView } from "@/features/command-results";
import { Button } from "@/shared/ui/button";
import { CopyButton } from "@/shared/ui/copy-button";
import { Markdown } from "@/shared/ui/markdown";
import { useCommandResultCard } from "../use-cases/use-command-result-card.use-case";

/**
 * A message's command result card (#752, ADR-0038 amendment 2) in place of its body: the frame (which command ran, for whom,
 * by which agent, about what, where it stands, the headline and the outcome) around the sections in the command's layout.
 * A card this client can't draw leaves the body, the headline, in its place.
 */
export function CommandResultCardView({ messageId, body }: { messageId: string; body: string }) {
	const { viewModel, handlers } = useCommandResultCard(messageId);
	const { card } = viewModel;
	if (!card) {
		return <Markdown body={body} labels={markdownLabels()} />;
	}
	return (
		<ResultFrameView
			frame={card.result.frame}
			actions={card.result.frame.actions.map((action) =>
				action.key === "copy" ? (
					<CopyButton
						key={action.key}
						variant="ghost"
						className="px-2 py-1 text-xs"
						value={card.markdown}
						label={action.label}
						copiedLabel={translate("commandResult.action.copied")}
						onCopy={handlers.onCopy}
					/>
				) : (
					<Button
						key={action.key}
						variant="ghost"
						className="px-2 py-1 text-xs"
						onClick={handlers.onRunAgain}
					>
						{action.label}
					</Button>
				),
			)}
		>
			<ResultLayoutView layout={card.layout} onReply={handlers.onReply} />
		</ResultFrameView>
	);
}
