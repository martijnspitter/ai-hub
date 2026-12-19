import { translate } from "@/core/i18n/translate";
import type { Message } from "@/features/channels";
import { panelValue, withDiffSearch, withPanel } from "@/shared/lib/panel";
import type { QuoteRowViewModel, QuoteViewModel } from "../types/anchored-comments.types";
import { lineParamOf, placeLabel } from "./anchor.mapper";

type Quote = NonNullable<Message["quote"]>;

function rowOf(line: Quote["lines"][number], index: number): QuoteRowViewModel {
	const kind = line.t === "+" ? "added" : line.t === "-" ? "removed" : "context";
	return {
		key: `${index}`,
		kind,
		sign: line.t === "+" ? "+" : line.t === "-" ? "−" : "",
		number: String(line.n ?? line.o ?? ""),
		text: line.s ?? "",
		withheld: line.withheld === true,
	};
}

/**
 * The quote above an anchored message (#444): the rows the anchor points at (the rows without `context`; those around
 * them are there for a diff view), the place in words and a link that opens the diff there. The hub copied the rows
 * from the stored diff, so what is shown is what the line said when it was commented on. `threadPath` is where the
 * diff opens beside the thread; without it there is no link.
 */
export function toQuoteViewModel(message: Message, threadPath: string): QuoteViewModel | null {
	const { anchor, quote } = message;
	if (!anchor || !quote || message.deleted) {
		return null;
	}
	const rows = quote.lines.filter((line) => !line.context).map(rowOf);
	const line = lineParamOf(anchor);
	return {
		path: quote.path,
		label: placeLabel(anchor),
		rows,
		more: quote.truncated ? translate("anchored.quote.more") : "",
		withheld: rows.some((row) => row.withheld) ? translate("anchored.quote.withheld") : "",
		href:
			threadPath === ""
				? null
				: withDiffSearch(withPanel(threadPath, panelValue.diff(anchor.diff_id)), {
						file: anchor.path,
						...(line ? { line } : {}),
					}),
	};
}
