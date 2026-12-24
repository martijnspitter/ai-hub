// Public surface of the channels feature. Other features and the app shell import only from here.
// Channels own the threads and messages projections of every space; the chat, threads and messages features show and post to them.

export { toMessage, toThread } from "./adapters/messages-mapping.adapter";
export { channelsFeature } from "./channels.feature";
export { GetThreadCommand } from "./commands/get-thread.command";
export { ListChannelsCommand } from "./commands/list-channels.command";
export { ListThreadsCommand } from "./commands/list-threads.command";
export { useChannelsRepository } from "./repositories/use-channels.repository";
export { useThreadsRepository } from "./repositories/use-threads.repository";
export { ChannelsServiceToken } from "./services/channels.service";
export { toProvenance } from "./services/provenance.mapper";
export { toStateLabel, toThreadTitle } from "./services/thread-title.mapper";
export {
	MESSAGE_POSTED,
	renamedMessage,
} from "./store/channel-events";
export {
	type ChannelsRootState,
	selectChannelById,
	selectChannelByName,
	selectChannels,
} from "./store/channels.slice";
export {
	type MessagesRootState,
	selectMessage,
	selectThreadMessages,
} from "./store/messages.slice";
export {
	channelsLoaded,
	olderThreadsLoaded,
	sidebarThreadsLoaded,
	spaceThreadsLoaded,
} from "./store/snapshots";
export {
	selectArchivedThreadsInChannel,
	selectLiveThreadsInChannel,
	selectOlderThreadsCursor,
	selectThread,
	type ThreadsRootState,
} from "./store/threads.slice";
export type {
	Actor,
	Card,
	Channel,
	Message,
	MessageAnchor,
	MessageAnswers,
	MessageQuote,
	NotifyMode,
	Reaction,
	ThreadSummary,
	ThreadsPage,
} from "./types/channel.types";

export { reactionEmojis } from "./types/channel.types";
