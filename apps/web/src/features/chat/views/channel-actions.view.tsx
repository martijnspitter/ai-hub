import { useChannelActions } from "../use-cases/use-channel-actions.use-case";

/** Publishes what the channel's thread list actions need. Renders nothing. */
export function ChannelActionsView({ channel, archived }: { channel: string; archived: boolean }) {
	useChannelActions(channel, archived);
	return null;
}
