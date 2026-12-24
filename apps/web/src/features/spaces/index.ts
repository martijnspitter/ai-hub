// Public surface of the spaces feature: how you get to a space (the sidebar, the command centre's views of channels and
// direct conversations, links) and what a page of one reads about it. Other features and the app shell import only from here.

export { useChatChannelRepository } from "./repositories/use-chat-channels.repository";
export {
	useArchivedThreadsRepository,
	useOlderThreadsCursorRepository,
	useSpaceThreadsRepository,
} from "./repositories/use-space-threads.repository";
export { spacePath } from "./services/space-link.mapper";
export { type OlderThreadsSpace, SpacesServiceToken } from "./services/spaces.service";
export { spacesFeature } from "./spaces.feature";
export type { ChatSpace, SpaceLink } from "./types/space.types";
export { ChatNavView } from "./views/chat-nav.view";
export { MeNavView } from "./views/me-nav.view";
export { SpaceLinkView } from "./views/space-link.view";
