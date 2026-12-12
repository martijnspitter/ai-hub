import { translate } from "@/core/i18n/translate";
import { paths } from "@/shared/lib/paths";
import { Badge } from "@/shared/ui/badge";
import { CommandLink } from "@/shared/ui/command-link";
import { NavRow, navRowControl } from "@/shared/ui/nav-row";
import { Selectable } from "@/shared/ui/selectable";
import {
	type ChannelThreadsTarget,
	useChannelThreads,
} from "../use-cases/use-channel-threads.use-case";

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
		<li className="flex flex-col gap-0.5">
			{viewModel.state === "loading" ? (
				<NavRow level={2} className="text-xs">
					<p role="status" className="py-1">
						{translate("channelThreads.loading")}
					</p>
				</NavRow>
			) : (
				<ul aria-label={viewModel.listLabel} className="flex flex-col gap-0.5">
					{viewModel.rows.map((row) => (
						<Selectable
							key={row.id}
							selected={selectedId === `${channel.rowPrefix}${row.id}`}
							onSelect={() => onSelect(`${channel.rowPrefix}${row.id}`)}
						>
							<NavRow level={2}>
								<CommandLink
									href={paths.channelThread(channel.name, row.id)}
									exact
									className={navRowControl}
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
							</NavRow>
						</Selectable>
					))}
				</ul>
			)}
			<NavRow level={2} className="text-xs">
				<CommandLink href={paths.channel(channel.name)} exact className={navRowControl}>
					{viewModel.moreLabel}
				</CommandLink>
			</NavRow>
		</li>
	);
}
