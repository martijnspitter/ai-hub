// Public surface of the channels feature. Other features and the app shell import only from here.
export {
	type ChannelsRootState,
	channelEventTypes,
	channelsReducer,
} from "./store/channels.slice";
export { ChannelListView } from "./views/channel-list.view";
