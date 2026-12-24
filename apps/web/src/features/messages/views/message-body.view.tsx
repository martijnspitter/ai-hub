import { markdownLabels } from "@/core/i18n/markdown-labels";
import { translate } from "@/core/i18n/translate";
import { LongContent } from "@/shared/ui/long-content";
import { Markdown } from "@/shared/ui/markdown";

/** A message's text as Markdown; a very long one folds behind Show more (#886). Its cards and reactions are not part of it. */
export function MessageBodyView({ body, repo = null }: { body: string; repo?: string | null }) {
	return (
		<LongContent
			labels={{
				showMore: translate("message.showMore"),
				showLess: translate("message.showLess"),
			}}
		>
			<Markdown body={body} repo={repo} labels={markdownLabels()} />
		</LongContent>
	);
}
