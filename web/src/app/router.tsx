// The app shell (TanStack Router, ADR-0018). Routes parse typed params and render one view; loaders never fetch.
import { createRootRoute, createRoute, createRouter, redirect } from "@tanstack/react-router";
import { ChannelListView, ChannelView, ThreadView } from "@/features/channels";
import { AppShellView } from "./layout/app-shell.view";
import { LevelPlaceholderView } from "./layout/level-placeholder.view";
import { NotFoundView } from "./layout/not-found.view";

const rootRoute = createRootRoute({
	component: AppShellView,
	notFoundComponent: NotFoundView,
});

const indexRoute = createRoute({
	getParentRoute: () => rootRoute,
	path: "/",
	beforeLoad: () => {
		throw redirect({ to: "/me" });
	},
});

const meRoute = createRoute({
	getParentRoute: () => rootRoute,
	path: "/me",
	component: () => (
		<LevelPlaceholderView titleKey="level.me.title" descriptionKey="level.me.description" />
	),
});

const directRoute = createRoute({
	getParentRoute: () => rootRoute,
	path: "/direct",
	component: () => (
		<LevelPlaceholderView titleKey="level.direct.title" descriptionKey="level.direct.description" />
	),
});

const channelsRoute = createRoute({
	getParentRoute: () => rootRoute,
	path: "/channels",
	component: ChannelListView,
});

const channelRoute = createRoute({
	getParentRoute: () => rootRoute,
	path: "/channels/$channel",
	component: function ChannelRoute() {
		const { channel } = channelRoute.useParams();
		return <ChannelView channel={channel} />;
	},
});

const threadRoute = createRoute({
	getParentRoute: () => rootRoute,
	path: "/channels/$channel/threads/$threadId",
	component: function ThreadRoute() {
		const { channel, threadId } = threadRoute.useParams();
		return <ThreadView key={threadId} channel={channel} threadId={threadId} />;
	},
});

const teamsRoute = createRoute({
	getParentRoute: () => rootRoute,
	path: "/teams",
	component: () => (
		<LevelPlaceholderView titleKey="nav.teams" descriptionKey="level.later.description" />
	),
});

const overviewRoute = createRoute({
	getParentRoute: () => rootRoute,
	path: "/overview",
	component: () => (
		<LevelPlaceholderView titleKey="nav.overview" descriptionKey="level.later.description" />
	),
});

const inboxRoute = createRoute({
	getParentRoute: () => rootRoute,
	path: "/inbox",
	component: () => (
		<LevelPlaceholderView titleKey="nav.inbox" descriptionKey="level.later.description" />
	),
});

const routeTree = rootRoute.addChildren([
	indexRoute,
	meRoute,
	directRoute,
	teamsRoute,
	channelsRoute,
	channelRoute,
	threadRoute,
	overviewRoute,
	inboxRoute,
]);

export function createAppRouter() {
	return createRouter({ routeTree });
}

export type AppRouter = ReturnType<typeof createAppRouter>;

declare module "@tanstack/react-router" {
	interface Register {
		router: AppRouter;
	}
}
