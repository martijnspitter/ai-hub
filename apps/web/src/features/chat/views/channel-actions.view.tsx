import { useChannelActions } from "../use-cases/use-channel-actions.use-case";

/** Publishes what the channel's thread list actions need. Renders nothing. */
export function ChannelActionsView({
	channel,
	archived,
	channelId,
	channelNotify,
	channelRepo,
}: {
	channel: string;
	archived: boolean;
	channelId: string;
	channelNotify: string;
	channelRepo: string;
}) {
	useChannelActions(channel, archived, channelId, channelNotify, channelRepo);
	return null;
}
