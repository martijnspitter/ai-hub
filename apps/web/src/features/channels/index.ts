// Public surface of the channels feature. Other features and the app shell import only from here.
// Channels own the threads and messages projections of every space; the chat feature shows and posts to them.
export { channelActions } from "./actions/channel.action";
export { notifyActions } from "./actions/notify.action";
export { reactionActions } from "./actions/reaction.action";

export { threadStateActions } from "./actions/thread-state.action";
export { toMessage, toThread } from "./adapters/messages-mapping.adapter";
export { registerChannelsFeature } from "./channels.feature";
export { CloseThreadCommand } from "./commands/close-thread.command";
export { GetThreadCommand } from "./commands/get-thread.command";
export { ListChannelsCommand } from "./commands/list-channels.command";
export { ListThreadsCommand } from "./commands/list-threads.command";
export { ReopenThreadCommand } from "./commands/reopen-thread.command";
export { useChannelsRepository } from "./repositories/use-channels.repository";
export { useThreadsRepository } from "./repositories/use-threads.repository";
export {
	channelEventTypes,
	MESSAGE_DELETED,
	MESSAGE_POSTED,
	renamedMessage,
} from "./store/channel-events";
export {
	type ChannelsRootState,
	channelsReducer,
	selectChannelById,
	selectChannelByName,
	selectChannels,
} from "./store/channels.slice";
export {
	type MessagesRootState,
	messagesReducer,
	selectMessage,
	selectThreadMessages,
} from "./store/messages.slice";
export { olderThreadsLoaded, spaceThreadsLoaded } from "./store/snapshots";
export {
	selectArchivedThreadsInChannel,
	selectLiveThreadsInChannel,
	selectOlderThreadsCursor,
	selectThread,
	selectThreadsInChannel,
	type ThreadsRootState,
	threadsReducer,
} from "./store/threads.slice";
export type {
	Actor,
	Card,
	Channel,
	Message,
	MessageAnswers,
	MessageDeletedPayload,
	MessageDeletion,
	MessagePostedPayload,
	NotifyMode,
	Reaction,
	ReactionEmoji,
	ThreadState,
	ThreadSummary,
	ThreadsPage,
} from "./types/channel.types";

export { reactionEmojis } from "./types/channel.types";
