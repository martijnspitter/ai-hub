import { translate } from "@/core/i18n/translate";
import { cx } from "@/shared/lib/cx";
import { CommandLink } from "@/shared/ui/command-link";
import { ScrollArea } from "@/shared/ui/scroll-area";
import type { QuoteViewModel } from "../types/anchored-comments.types";

const rowTone = {
	added: "bg-diff-added",
	removed: "bg-diff-removed",
	context: "bg-surface",
} as const;

/**
 * The block above an anchored message in a thread (#444): the file and the place, the rows the anchor points at (as
 * the hub copied them from the diff, so a rewrite of the file doesn't change what was said), and a link that opens the
 * diff at that line. A withheld row says so instead of showing text.
 */
export function QuoteView({ quote }: { quote: QuoteViewModel }) {
	return (
		<figure
			data-anchor-quote
			aria-label={translate("anchored.quote.label", { path: quote.path, place: quote.label })}
			className="flex flex-col overflow-clip rounded-panel border border-line bg-surface"
		>
			<figcaption className="flex flex-wrap items-center gap-x-2 bg-panel px-2.5 py-1 font-mono text-xs">
				<span className="min-w-0 truncate font-semibold text-ink">{quote.path}</span>
				<span className="text-ink-muted">{quote.label}</span>
				{quote.href && (
					<CommandLink
						href={quote.href}
						className="ml-auto font-sans text-accent-strong hover:underline"
					>
						{translate("anchored.quote.open")}
					</CommandLink>
				)}
			</figcaption>
			<ScrollArea axis="x" surface="surface">
				<table className="w-full border-collapse font-mono text-xs leading-5">
					<tbody>
						{quote.rows.map((row) => (
							<tr key={row.key} data-quote-row={row.kind} className={rowTone[row.kind]}>
								<td className="w-10 select-none px-2 text-right text-diff-number">{row.number}</td>
								<td className="w-4 select-none text-center text-ink-muted">{row.sign}</td>
								<td
									className={cx(
										"whitespace-pre px-2 text-code-foreground",
										row.withheld && "font-sans text-ink-muted italic",
									)}
								>
									{row.withheld ? translate("anchored.quote.withheldRow") : row.text}
								</td>
							</tr>
						))}
					</tbody>
				</table>
			</ScrollArea>
			{(quote.more || quote.withheld) && (
				<p className="px-2.5 py-1 text-ink-muted text-xs">
					{[quote.more, quote.withheld].filter(Boolean).join(" ")}
				</p>
			)}
		</figure>
	);
}
