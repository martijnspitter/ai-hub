import type { ReactNode } from "react";
import { markdownLabels } from "@/core/i18n/markdown-labels";
import { translate } from "@/core/i18n/translate";
import { cx } from "@/shared/lib/cx";
import { Button } from "@/shared/ui/button";
import { Dialog } from "@/shared/ui/dialog";
import { Icon } from "@/shared/ui/icon";
import { Markdown } from "@/shared/ui/markdown";
import { ScrollArea } from "@/shared/ui/scroll-area";
import type { AskContextViewModel } from "../types/ask.types";

const labelsOf = () => ({
	show: translate("asks.context.show"),
	hide: translate("asks.context.hide"),
	recommendation: translate("asks.context.recommendation"),
	context: translate("asks.context.context"),
	options: translate("asks.context.options"),
	close: translate("asks.context.close"),
	markdown: markdownLabels(),
});
type AskContextLabels = ReturnType<typeof labelsOf>;

/**
 * What an agent handed over with an ask (#609, #621), on its card and on its inbox item: the recommendation (cut to
 * two lines while folded), "Show context", and once open the context and what each option means, inline, or as a sheet on
 * a narrow screen where `answers` stays pinned at the bottom so the person answers after reading. The caller draws
 * `answers` itself while the context is not a sheet.
 */
export function AskContextView({
	context,
	heading,
	answers,
	onToggle,
}: {
	context: AskContextViewModel;
	/** What the sheet is about, e.g. who asks. */
	heading: string;
	/** The answer buttons (and their confirmation and note), pinned at the bottom of the sheet. */
	answers: ReactNode;
	onToggle: () => void;
}) {
	const labels = labelsOf();
	const inline = context.expanded && !context.sheet;
	return (
		<div data-ask-context className="flex flex-col gap-1.5">
			{context.recommendation && (
				<section aria-label={labels.recommendation} className="min-w-0">
					<p className="text-ink-muted text-xs">{labels.recommendation}</p>
					<div className={cx(!inline && "line-clamp-2")}>
						<Markdown body={context.recommendation} labels={labels.markdown} />
					</div>
				</section>
			)}
			<Button
				variant="ghost"
				className="min-h-11 self-start md:min-h-0"
				aria-expanded={context.expanded}
				onClick={onToggle}
			>
				{context.expanded ? labels.hide : labels.show}
				<Icon name={context.expanded ? "chevronDown" : "chevronRight"} />
			</Button>
			{inline && <AskContextBody context={context} labels={labels} withRecommendation={false} />}
			{context.sheet && (
				<Dialog
					placement="sheet"
					open={context.expanded}
					onOpenChange={(open) => {
						if (!open) {
							onToggle();
						}
					}}
					title={labels.context}
					closeLabel={labels.close}
				>
					<div className="flex min-h-0 flex-1 flex-col">
						<ScrollArea className="flex-1" viewportClassName="px-4 pb-3">
							<p className="pr-12 font-medium text-sm">{heading}</p>
							<AskContextBody context={context} labels={labels} withRecommendation />
						</ScrollArea>
						<div className="flex shrink-0 flex-col gap-2 border-line border-t bg-panel p-3">
							{answers}
						</div>
					</div>
				</Dialog>
			)}
		</div>
	);
}

function AskContextBody({
	context,
	labels,
	withRecommendation,
}: {
	context: AskContextViewModel;
	labels: AskContextLabels;
	withRecommendation: boolean;
}) {
	return (
		<div className="flex flex-col gap-3 pt-1">
			{context.context && (
				<section aria-label={labels.context} className="min-w-0">
					<Markdown body={context.context} labels={labels.markdown} />
				</section>
			)}
			{context.options.length > 0 && (
				<section
					aria-label={labels.options}
					className="grid gap-3 [grid-template-columns:repeat(auto-fit,minmax(min(100%,16rem),1fr))]"
				>
					{context.options.map((option) => (
						<article
							key={option.key}
							aria-label={option.label}
							className="flex min-w-0 flex-col gap-1 rounded-panel border border-line bg-surface p-3"
						>
							<h4 className="font-medium text-sm">{option.label}</h4>
							<Markdown body={option.analysis} labels={labels.markdown} />
						</article>
					))}
				</section>
			)}
			{withRecommendation && context.recommendation && (
				<section aria-label={labels.recommendation} className="min-w-0">
					<p className="text-ink-muted text-xs">{labels.recommendation}</p>
					<Markdown body={context.recommendation} labels={labels.markdown} />
				</section>
			)}
			{context.noCodeReason && <p className="text-ink-muted text-xs">{context.noCodeReason}</p>}
		</div>
	);
}
