import type {
	CommandItemAction,
	CommandViewData,
	CommandViewItem,
	CommandViewOption,
} from "@/core/actions/command-view";
import { translate } from "@/core/i18n/translate";
import type { Channel, Message } from "@/features/channels";
import { fuzzyScore } from "@/shared/lib/fuzzy";
import { paths } from "@/shared/lib/paths";

/** The accessory options of the channels view: every channel, the ones you are in, or the ones you are not. */
export const channelsWhereAll = "all";
export const channelsWhereJoined = "joined";
export const channelsWhereNotJoined = "notJoined";

export function toChannelsOptions(): CommandViewOption[] {
	return [
		{ id: channelsWhereAll, label: translate("channels.view.where.all") },
		{ id: channelsWhereJoined, label: translate("channels.view.where.joined") },
		{ id: channelsWhereNotJoined, label: translate("channels.view.where.notJoined") },
	];
}

/** What the hub makes of a typed name: lowercase letters, digits and dashes (it normalises too; this is the preview). */
export function channelNameFrom(text: string): string {
	return text
		.trim()
		.replace(/^#/, "")
		.toLowerCase()
		.replace(/[\s_]+/g, "-")
		.replace(/[^a-z0-9-]/g, "")
		.replace(/-+/g, "-")
		.replace(/^-|-$/g, "");
}

export interface ChannelsViewInput {
	readonly channels: readonly Channel[];
	readonly query: string;
	readonly where: string;
	readonly state: "loading" | "ready" | "failed";
}

const hintOf = (channel: Channel): string => {
	const about =
		channel.topic === ""
			? translate(channel.memberCount === 1 ? "channels.members.one" : "channels.members.other", {
					count: channel.memberCount,
				})
			: channel.topic;
	return channel.isMember ? about : `${about} · ${translate("channels.view.notJoined")}`;
};

const toItem = (channel: Channel): CommandViewItem => {
	const open: CommandItemAction = {
		actionId: "nav.open",
		data: { path: paths.channel(channel.name) },
		label: "actions.channel.open",
	};
	const notify = { channelId: channel.id, channelNotify: channel.notify ?? "normal" };
	return {
		id: channel.name,
		label: translate("channels.name", { name: channel.name }),
		hint: hintOf(channel),
		actions: channel.isMember
			? {
					primary: open,
					more: [
						{ actionId: "channel.toggleMute", data: notify, label: "actions.channel.toggleMute" },
						{
							actionId: "channel.toggleFollow",
							data: notify,
							label: "actions.channel.toggleFollow",
						},
					],
				}
			: {
					primary: {
						actionId: "channel.join",
						data: { channel: channel.name, open: "true" },
						label: "actions.channel.joinAndOpen",
					},
					secondary: {
						actionId: "channel.join",
						data: { channel: channel.name },
						label: "actions.channel.join",
						stays: true,
					},
				},
		detail: { channelId: channel.id, channel: channel.name, topic: channel.topic },
	};
};

/**
 * The channels you may see, as the items of the `chat.channels` view (the command centre filters them by what is typed;
 * `where` narrows them to the ones you are in or not). `↵` opens a channel you are in, or joins and opens one you are
 * not; `⌘↵` only joins it. When nothing matches the typed text and it names a channel that does not exist, the one row is
 * "Create #name", which creates it (empty topic) and opens it.
 */
export function toChannelsViewData(input: ChannelsViewInput): CommandViewData {
	const { channels, query, where, state } = input;
	const options = toChannelsOptions();
	if (state !== "ready" && channels.length === 0) {
		return { state, items: [], options };
	}
	const items = channels
		.filter(
			(channel) =>
				where === channelsWhereAll ||
				(where === channelsWhereJoined ? channel.isMember : !channel.isMember),
		)
		.map(toItem);
	const typed = query.trim();
	const name = channelNameFrom(typed);
	const matches = items.some(
		(item) => fuzzyScore(typed, item.label) !== null || fuzzyScore(typed, item.hint ?? "") !== null,
	);
	if (!matches && name !== "" && !channels.some((channel) => channel.name === name)) {
		items.push({
			id: "create",
			label: translate("channels.create", { name }),
			// The typed text is in the row, so the command centre's own filter keeps it.
			hint: translate("channels.view.createHint", { query: typed }),
			actions: {
				primary: {
					actionId: "channel.create",
					data: { name, open: "true" },
					label: "actions.channel.create",
				},
			},
			detail: { create: "true", channel: name },
		});
	}
	return { state: "ready", items, options };
}

export interface ChannelDetailMessage {
	readonly id: string;
	readonly author: string;
	readonly text: string;
}

/** How many of the latest threads the detail pane shows. */
export const channelDetailCount = 3;

/** The roots of the latest threads, newest first, as the detail pane shows them (the roots come latest activity first). */
export function toChannelDetailMessages(
	roots: readonly Pick<Message, "id" | "author" | "body" | "deleted">[],
): ChannelDetailMessage[] {
	return roots
		.filter((message) => !message.deleted)
		.slice(0, channelDetailCount)
		.map((message) => ({
			id: message.id,
			author: message.author.display_name,
			text: message.body,
		}));
}
