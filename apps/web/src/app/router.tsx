// The app shell (TanStack Router, ADR-0018). Routes parse typed params and render one view; loaders never fetch.
import { createRootRoute, createRoute, createRouter, redirect } from "@tanstack/react-router";
import { AgentCockpitView } from "@/features/agent";
import { ChannelListView } from "@/features/channels";
import { ChatView, NewConversationView } from "@/features/chat";
import { InboxView } from "@/features/inbox";
import { AgentProfileView } from "@/features/profiles";
import { AppShellView, LevelPlaceholderView, NotFoundView } from "@/features/shell";
import { TaskListView } from "@/features/tasks";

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

// The conversation with your own agent.
const meRoute = createRoute({
	getParentRoute: () => rootRoute,
	path: "/me",
	component: () => <ChatView space={{ kind: "self" }} threadId={null} />,
});

const meThreadRoute = createRoute({
	getParentRoute: () => rootRoute,
	path: "/me/threads/$threadId",
	component: function MeThreadRoute() {
		const { threadId } = meThreadRoute.useParams();
		return <ChatView space={{ kind: "self" }} threadId={threadId} />;
	},
});

// Start a direct conversation.
const directRoute = createRoute({
	getParentRoute: () => rootRoute,
	path: "/direct",
	component: NewConversationView,
});

const conversationRoute = createRoute({
	getParentRoute: () => rootRoute,
	path: "/direct/$conversationId",
	component: function ConversationRoute() {
		const { conversationId } = conversationRoute.useParams();
		return <ChatView space={{ kind: "direct", conversationId }} threadId={null} />;
	},
});

const conversationThreadRoute = createRoute({
	getParentRoute: () => rootRoute,
	path: "/direct/$conversationId/threads/$threadId",
	component: function ConversationThreadRoute() {
		const { conversationId, threadId } = conversationThreadRoute.useParams();
		return <ChatView space={{ kind: "direct", conversationId }} threadId={threadId} />;
	},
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
		return <ChatView space={{ kind: "channel", channel }} threadId={null} />;
	},
});

const threadRoute = createRoute({
	getParentRoute: () => rootRoute,
	path: "/channels/$channel/threads/$threadId",
	component: function ThreadRoute() {
		const { channel, threadId } = threadRoute.useParams();
		return <ChatView space={{ kind: "channel", channel }} threadId={threadId} />;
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
	component: InboxView,
});

// Your agent's cockpit: its presence, runners and sessions (#16).
const agentRoute = createRoute({
	getParentRoute: () => rootRoute,
	path: "/agent",
	component: AgentCockpitView,
});

// An agent's profile: everyone reads it; its owner can change it (#172).
const agentProfileRoute = createRoute({
	getParentRoute: () => rootRoute,
	path: "/agents/$agentId",
	component: function AgentProfileRoute() {
		const { agentId } = agentProfileRoute.useParams();
		return <AgentProfileView agentId={agentId} />;
	},
});

// A channel's tasks (#174).
const channelTasksRoute = createRoute({
	getParentRoute: () => rootRoute,
	path: "/channels/$channel/tasks",
	component: function ChannelTasksRoute() {
		const { channel } = channelTasksRoute.useParams();
		return <TaskListView channel={channel} />;
	},
});

const routeTree = rootRoute.addChildren([
	indexRoute,
	meRoute,
	meThreadRoute,
	directRoute,
	conversationRoute,
	conversationThreadRoute,
	teamsRoute,
	channelsRoute,
	channelRoute,
	threadRoute,
	overviewRoute,
	inboxRoute,
	agentRoute,
	agentProfileRoute,
	channelTasksRoute,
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
