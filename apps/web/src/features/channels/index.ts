// Public surface of the channels feature. Other features and the app shell import only from here.
// Channels own the threads and messages projections of every space; the chat feature shows and posts to them.
export { channelActions } from "./actions/channel.action";
export { toMessage, toThread } from "./adapters/messages-mapping.adapter";
export { registerChannelsFeature } from "./channels.feature";
export { GetThreadCommand } from "./commands/get-thread.command";
export { ListChannelsCommand } from "./commands/list-channels.command";
export { ListThreadsCommand } from "./commands/list-threads.command";
export { useChannelsRepository } from "./repositories/use-channels.repository";
export { useThreadsRepository } from "./repositories/use-threads.repository";
export { channelEventTypes, MESSAGE_DELETED, MESSAGE_POSTED } from "./store/channel-events";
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
	MessageDeletedPayload,
	MessageDeletion,
	MessagePostedPayload,
	ThreadSummary,
	ThreadsPage,
} from "./types/channel.types";
export { ChannelListView } from "./views/channel-list.view";
