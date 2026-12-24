// Public surface of the channel-threads feature: a channel in the sidebar unfolds into its last threads (#553).
// The spaces feature draws the channel rows and nests `ChannelThreadsView` in them.

export { channelThreadsFeature } from "./channel-threads.feature";
export { useSidebarRows } from "./use-cases/use-sidebar-rows.use-case";
export { ChannelFoldToggleView } from "./views/channel-fold-toggle.view";
export { ChannelThreadsView } from "./views/channel-threads.view";
