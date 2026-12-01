// Public surface of the channels feature. Other features and the app shell import only from here.
export { registerChannelsFeature } from "./channels.feature";
export { channelEventTypes } from "./store/channel-events";
export { type ChannelsRootState, channelsReducer } from "./store/channels.slice";
export { type MessagesRootState, messagesReducer } from "./store/messages.slice";
export { type ThreadsRootState, threadsReducer } from "./store/threads.slice";
export { ChannelView } from "./views/channel.view";
export { ChannelListView } from "./views/channel-list.view";
export { ThreadView } from "./views/thread.view";
