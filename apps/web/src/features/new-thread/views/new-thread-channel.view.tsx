import type { ReactNode } from "react";
import { translate } from "@/core/i18n/translate";
import { cx } from "@/shared/lib/cx";
import { AvatarRow } from "@/shared/ui/avatar-row";
import { Badge } from "@/shared/ui/badge";
import { Button } from "@/shared/ui/button";
import { Icon } from "@/shared/ui/icon";
import { IconButton } from "@/shared/ui/icon-button";
import { KeyCaps } from "@/shared/ui/key-caps";
import type { ChannelSample } from "../types/new-thread.types";

/** The key that starts a thread in a channel. */
const newThreadKey = "C";

/** The channel's repo as a quiet tag after its name (#604), as `ChannelRepoTagView` draws it. */
function RepoTag({ repo }: { repo: string }) {
	return (
		<span
			data-testid="channel-repo-tag"
			className="flex min-w-0 items-center gap-1 rounded-control border border-line px-2 py-0.5 text-ink-muted text-xs"
		>
			<Icon name="repo" className="size-3 shrink-0" />
			<span className="truncate">{repo}</span>
		</span>
	);
}

/** The button that opens the form, in the header (A and C), with its key; the key caps only where a keyboard is. */
export function NewThreadButtonView({
	narrow = false,
	expanded,
}: {
	narrow?: boolean;
	/** The form is open: the button says so. */
	expanded?: boolean;
}) {
	return (
		<Button
			variant="primary"
			data-testid="new-thread-button"
			aria-label={translate("newThread.button")}
			title={translate("newThread.key.hint", { key: newThreadKey })}
			{...(expanded !== undefined ? { "aria-expanded": expanded } : {})}
			className={cx(narrow && "min-h-11")}
		>
			<Icon name="plus" />
			{translate("newThread.button")}
			{!narrow && (
				<kbd className="rounded-control bg-accent-ink/20 px-1.5 font-mono text-xs">
					{newThreadKey}
				</kbd>
			)}
		</Button>
	);
}

/** B: one folded line at the top of the list. It looks like a button, not a field; a click unfolds the form in place. */
export function FoldedNewThreadView({
	channel,
	narrow = false,
}: {
	channel: string;
	narrow?: boolean;
}) {
	return (
		<button
			type="button"
			data-testid="new-thread-folded"
			aria-expanded={false}
			className={cx(
				"flex w-full items-center gap-2 rounded-control border border-line border-dashed px-3 py-2 text-left text-ink-muted text-sm hover:bg-hover focus-visible:outline-2 focus-visible:outline-focus",
				narrow && "min-h-11",
			)}
		>
			<Icon name="plus" />
			<span className="min-w-0 flex-1 truncate">{translate("newThread.folded", { channel })}</span>
			{!narrow && <KeyCaps keys={[newThreadKey]} />}
		</button>
	);
}

/**
 * The channel's header without a composer below it: its name, repo and star, then (at the right) the New thread button,
 * the members and the notification menu, and the topic. On a phone the button is full width under the topic.
 */
export function ChannelHeaderView({
	channel,
	narrow = false,
	children,
}: {
	channel: ChannelSample;
	narrow?: boolean;
	/** The New thread button, when the header has it. */
	children?: ReactNode;
}) {
	return (
		<header className="flex flex-col gap-1">
			<div className="flex min-w-0 flex-wrap items-center gap-x-2 gap-y-2">
				<h5 className="shrink-0 font-semibold text-2xl">{channel.name}</h5>
				<RepoTag repo={channel.repo} />
				<IconButton
					icon="star"
					label={translate("newThread.channel.star", { channel: channel.name })}
				/>
				<div className="ml-auto flex shrink-0 items-center gap-2">
					{!narrow && children}
					<AvatarRow
						label={translate("newThread.channel.members")}
						shown={channel.shown}
						more={channel.more}
						moreText={channel.moreText}
						moreLabel={channel.moreLabel}
					/>
					<IconButton
						icon="bell"
						label={translate("newThread.channel.notify", { channel: channel.name })}
					/>
				</div>
			</div>
			<p className="text-ink-muted text-sm">{channel.topic}</p>
			{narrow && children && <div className="pt-2 [&>*]:w-full">{children}</div>}
		</header>
	);
}

/**
 * The threads of the channel, newest activity first: each its first line, who started it and how it went on, and the
 * unread marker. `lead` is what sits above them (B's folded line or its form); an empty channel says what to do.
 */
export function ChannelThreadsView({
	channel,
	narrow = false,
	lead,
}: {
	channel: ChannelSample;
	narrow?: boolean;
	lead?: ReactNode;
}) {
	return (
		<div className="flex min-h-0 flex-col gap-2">
			<div className="flex items-center gap-4">
				<h6 className="font-medium text-ink-muted text-xs">
					{translate("newThread.channel.threads")}
				</h6>
				<span className="text-accent-strong text-sm">
					{translate("newThread.channel.archived")}
				</span>
			</div>
			{lead}
			{channel.threads.length === 0 ? (
				<p className="rounded-control bg-surface-sunken px-3 py-4 text-ink-muted text-sm">
					{translate("newThread.channel.empty")}
				</p>
			) : (
				<ol aria-label={translate("newThread.channel.threads")} className="flex flex-col">
					{channel.threads.map((thread) => (
						<li
							key={thread.key}
							className={cx(
								"flex items-center gap-3 border-line border-t py-2.5 first:border-t-0",
								narrow && "min-h-16",
							)}
						>
							<span className="flex min-w-0 flex-1 flex-col gap-0.5">
								<span
									className={cx(
										"truncate text-sm",
										thread.unreadCount > 0 ? "font-semibold" : "font-medium",
									)}
								>
									{thread.title}
								</span>
								<span className="truncate text-ink-muted text-xs">{thread.byline}</span>
							</span>
							{thread.stateLabel && <Badge>{thread.stateLabel}</Badge>}
							{thread.unreadCount > 0 && (
								<Badge tone="accent" aria-label={thread.unreadLabel}>
									{thread.unreadCount}
								</Badge>
							)}
						</li>
					))}
				</ol>
			)}
		</div>
	);
}
