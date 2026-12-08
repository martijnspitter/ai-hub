import { translate } from "@/core/i18n/translate";
import { paths } from "@/shared/lib/paths";
import { Badge } from "@/shared/ui/badge";
import { CommandLink } from "@/shared/ui/command-link";
import { Selectable } from "@/shared/ui/selectable";
import {
	type ChannelThreadsTarget,
	useChannelThreads,
} from "../use-cases/use-channel-threads.use-case";

const rowClass =
	"flex min-w-0 flex-1 items-center justify-between gap-2 rounded-control px-2 py-1 text-ink-muted hover:bg-hover hover:text-ink";
const moreClass =
	"block rounded-control px-2 py-1 text-ink-muted text-xs hover:bg-hover hover:text-ink";

/**
 * A channel's threads in the sidebar (#553): up to five rows nested (indented) under the channel, each its first line
 * with its unread marker, the working mark and "Closed", then "More in #channel". Nothing while the channel is folded.
 * `selectedId` and `onSelect` are the sidebar's keyboard selection (`j`/`k` move through these rows too).
 */
export function ChannelThreadsView({
	channel,
	selectedId,
	onSelect,
}: {
	channel: ChannelThreadsTarget;
	selectedId: string | null;
	onSelect: (id: string) => void;
}) {
	const { viewModel } = useChannelThreads(channel);
	if (viewModel.state === "folded") {
		return null;
	}
	return (
		<li className="ml-4 flex flex-col gap-0.5">
			{viewModel.state === "loading" ? (
				<p role="status" className="px-2 py-1 text-ink-muted text-xs">
					{translate("channelThreads.loading")}
				</p>
			) : (
				<ul aria-label={viewModel.listLabel} className="flex flex-col gap-0.5">
					{viewModel.rows.map((row) => (
						<Selectable
							key={row.id}
							selected={selectedId === row.id}
							onSelect={() => onSelect(row.id)}
							className="flex items-center"
						>
							<CommandLink
								href={paths.channelThread(channel.name, row.id)}
								exact
								className={rowClass}
								activeClassName="bg-selected font-medium text-ink"
							>
								<span className={row.unread > 0 ? "truncate font-semibold text-ink" : "truncate"}>
									{row.title}
								</span>
								<span className="flex shrink-0 items-center gap-1">
									{row.closedLabel && <Badge>{row.closedLabel}</Badge>}
									{row.working && (
										<span
											role="img"
											aria-label={translate("channelThreads.working")}
											title={translate("channelThreads.working")}
											className="size-2 shrink-0 animate-pulse rounded-full bg-success motion-reduce:animate-none"
										/>
									)}
									{row.unreadLabel && (
										<Badge tone="accent" aria-label={row.unreadLabel}>
											{row.unread}
										</Badge>
									)}
									{row.dot && (
										<span
											role="img"
											aria-label={translate("chat.mentioned")}
											title={translate("chat.mentioned")}
											className="size-2 shrink-0 rounded-full bg-accent"
										/>
									)}
								</span>
							</CommandLink>
						</Selectable>
					))}
				</ul>
			)}
			<CommandLink href={paths.channel(channel.name)} exact className={moreClass}>
				{viewModel.moreLabel}
			</CommandLink>
		</li>
	);
}
