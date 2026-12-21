import { cx } from "@/shared/lib/cx";
import { CommandLink } from "@/shared/ui/command-link";
import { Icon } from "@/shared/ui/icon";
import type { DiffBannerViewModel } from "../types/diff-code.types";

const link =
	"inline-flex items-center gap-1 rounded-control font-medium text-accent-strong hover:underline focus-visible:outline-2 focus-visible:outline-focus max-md:min-h-11";

/**
 * One line of words and a link above the stream: a newer version a push made (`newer`: an app link, announced politely
 * as it appears) or the files GitHub has that the diff doesn't list (`omitted`: external, new tab, `noopener noreferrer`).
 */
export function DiffBannerView({
	banner,
	name,
}: {
	banner: DiffBannerViewModel;
	name: "newer" | "omitted";
}) {
	const newer = name === "newer";
	const tone = newer ? "bg-accent-soft text-ink" : "bg-surface-sunken text-ink-muted";
	return (
		<p
			data-diff-banner={name}
			role={newer ? "status" : undefined}
			className={cx(
				"flex flex-wrap items-center gap-x-2 border-line border-b px-3 py-1 text-xs",
				tone,
			)}
		>
			<span>{banner.text}</span>
			{newer ? (
				<CommandLink href={banner.href} exact className={link}>
					{banner.linkLabel}
				</CommandLink>
			) : (
				<a href={banner.href} target="_blank" rel="noopener noreferrer" className={link}>
					{banner.linkLabel}
					<Icon name="link" className="size-3" />
				</a>
			)}
		</p>
	);
}
