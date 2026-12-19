// The app shell (TanStack Router, ADR-0018). Routes parse typed params and render one view; loaders never fetch.
import { createRootRoute, createRoute, createRouter, redirect } from "@tanstack/react-router";
import { lazy } from "react";
import {
	CodeCopyProvider,
	LinkOpenProvider,
	NavigationProvider,
	VisualizationProvider,
} from "@/core/adapters/navigation.adapter";
import { AgentCockpitView } from "@/features/agent";
import { ChatView } from "@/features/chat";
import { CommandViewLinkView } from "@/features/command-centre";
import { DesignViewerView } from "@/features/designs";
import { DiffPageView } from "@/features/diffs";
import { InboxView, ThreadLinkView } from "@/features/inbox";
import { GetStartedView } from "@/features/onboarding";
import { AgentDirectoryView, AgentProfileView } from "@/features/profiles";
import { ScheduledListView } from "@/features/scheduled-list";
import { searchCommandView } from "@/features/search";
import { SettingsSectionView } from "@/features/settings";
import { AppShellView, NotFoundView } from "@/features/shell";
import { SwarmChannelView, SwarmListView } from "@/features/swarms";
import { WorkView } from "@/features/work";
import { diffSearch, panelSearch } from "@/shared/lib/panel";

// Every link in the app goes through the command bus: the provider tells `CommandLink` how (#220).
const rootRoute = createRootRoute({
	component: () => (
		<NavigationProvider>
			<CodeCopyProvider>
				<LinkOpenProvider>
					<VisualizationProvider>
						<AppShellView />
					</VisualizationProvider>
				</LinkOpenProvider>
			</CodeCopyProvider>
		</NavigationProvider>
	),
	notFoundComponent: NotFoundView,
});

const indexRoute = createRoute({
	getParentRoute: () => rootRoute,
	path: "/",
	component: WorkView,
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
	// Absent stays absent. `?message=` is the message a search result opens the thread at (#314).
	validateSearch: (search: Record<string, unknown>) => ({
		...(typeof search.message === "string" ? { message: search.message } : {}),
		...panelSearch(search.panel),
		...diffSearch(search),
	}),
	component: function MeThreadRoute() {
		const { threadId } = meThreadRoute.useParams();
		const { message, panel, ...diff } = meThreadRoute.useSearch();
		return (
			<ChatView
				space={{ kind: "self" }}
				threadId={threadId}
				messageId={message ?? ""}
				panel={panel ?? ""}
				diff={diff}
			/>
		);
	},
});

// The sidebar holds the direct conversations and "New" opens a picker (#282): there is no list page, the path leads home.
const directRoute = createRoute({
	getParentRoute: () => rootRoute,
	path: "/direct",
	beforeLoad: () => {
		throw redirect({ href: "/", replace: true });
	},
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
	// Absent stays absent. `?message=` is the message a search result opens the thread at (#314).
	validateSearch: (search: Record<string, unknown>) => ({
		...(typeof search.message === "string" ? { message: search.message } : {}),
		...panelSearch(search.panel),
		...diffSearch(search),
	}),
	component: function ConversationThreadRoute() {
		const { conversationId, threadId } = conversationThreadRoute.useParams();
		const { message, panel, ...diff } = conversationThreadRoute.useSearch();
		return (
			<ChatView
				space={{ kind: "direct", conversationId }}
				threadId={threadId}
				messageId={message ?? ""}
				panel={panel ?? ""}
				diff={diff}
			/>
		);
	},
});

// Same for channels: the sidebar lists yours and "+" browses, joins and creates (#282); the old list leads home.
const channelsRoute = createRoute({
	getParentRoute: () => rootRoute,
	path: "/channels",
	beforeLoad: () => {
		throw redirect({ href: "/", replace: true });
	},
});

const channelRoute = createRoute({
	getParentRoute: () => rootRoute,
	path: "/channels/$channel",
	// Absent stays absent. `?archived=true` is the channel's "Archived" filter (#287).
	validateSearch: (search: Record<string, unknown>) => ({
		...(search.archived === true || search.archived === "true" ? { archived: true } : {}),
	}),
	component: function ChannelRoute() {
		const { channel } = channelRoute.useParams();
		const { archived } = channelRoute.useSearch();
		return (
			<ChatView space={{ kind: "channel", channel }} threadId={null} archived={archived === true} />
		);
	},
});

const threadRoute = createRoute({
	getParentRoute: () => rootRoute,
	path: "/channels/$channel/threads/$threadId",
	// Absent stays absent. `?message=` is the message a search result opens the thread at (#314).
	validateSearch: (search: Record<string, unknown>) => ({
		...(typeof search.message === "string" ? { message: search.message } : {}),
		...panelSearch(search.panel),
		...diffSearch(search),
	}),
	component: function ThreadRoute() {
		const { channel, threadId } = threadRoute.useParams();
		const { message, panel, ...diff } = threadRoute.useSearch();
		return (
			<ChatView
				space={{ kind: "channel", channel }}
				threadId={threadId}
				messageId={message ?? ""}
				panel={panel ?? ""}
				diff={diff}
			/>
		);
	},
});

// Teams and Overview were "later" placeholders nobody reached (#405); they return with their feature (M5). Until then the old paths lead home.
const teamsRoute = createRoute({
	getParentRoute: () => rootRoute,
	path: "/teams",
	beforeLoad: () => {
		throw redirect({ href: "/", replace: true });
	},
});

const overviewRoute = createRoute({
	getParentRoute: () => rootRoute,
	path: "/overview",
	beforeLoad: () => {
		throw redirect({ href: "/", replace: true });
	},
});

// What a push notification opens (#427): it names only the thread, so this finds its page through your inbox.
const threadLinkRoute = createRoute({
	getParentRoute: () => rootRoute,
	path: "/threads/$threadId",
	component: function ThreadLinkRoute() {
		const { threadId } = threadLinkRoute.useParams();
		return <ThreadLinkView threadId={threadId} />;
	},
});

const inboxRoute = createRoute({
	getParentRoute: () => rootRoute,
	path: "/inbox",
	component: InboxView,
});

// Your scheduled messages (#309): the hub posts them later, as you. The sidebar row appears while something is scheduled.
const scheduledRoute = createRoute({
	getParentRoute: () => rootRoute,
	path: "/scheduled",
	component: ScheduledListView,
});

// A design full size (#786, ADR-0039): a place of its own, not in the thread. `?variants=` holds the card's other designs.
// Offered only where the web offers designs; the artifact API is not wired yet.
const designRoute = createRoute({
	getParentRoute: () => rootRoute,
	path: "/designs/$artifactId",
	// Absent stays absent.
	validateSearch: (search: Record<string, unknown>) => ({
		...(typeof search.variants === "string" && search.variants !== ""
			? { variants: search.variants }
			: {}),
	}),
	component: function DesignRoute() {
		const { artifactId } = designRoute.useParams();
		const { variants } = designRoute.useSearch();
		return (
			<DesignViewerView artifactId={artifactId} variantIds={variants ? variants.split(",") : []} />
		);
	},
});

// A diff full width (#443, ADR-0036): the thread's own place for reading one, not beside it. `?file=`, `?hunk=` and `?mode=`
// say where in it. Offered only where the web offers diffs; the artifact API for kind `diff` is not wired yet.
const diffRoute = createRoute({
	getParentRoute: () => rootRoute,
	path: "/threads/$threadId/diff/$diffId",
	// Absent stays absent.
	validateSearch: (search: Record<string, unknown>) => diffSearch(search),
	component: function DiffRoute() {
		const { threadId, diffId } = diffRoute.useParams();
		return <DiffPageView threadId={threadId} diffId={diffId} search={diffRoute.useSearch()} />;
	},
});

// The "Get started" checklist (#260). Its entry point is a card on the home page; move the link when the sidebar is decided.
const getStartedRoute = createRoute({
	getParentRoute: () => rootRoute,
	path: "/get-started",
	component: GetStartedView,
});

// Your agent's cockpit, "Sessions" (#281): its presence, runners and sessions (#16).
const sessionsRoute = createRoute({
	getParentRoute: () => rootRoute,
	path: "/sessions",
	component: AgentCockpitView,
});

// The cockpit was /agent before #281; the old path leads to /sessions.
const agentRoute = createRoute({
	getParentRoute: () => rootRoute,
	path: "/agent",
	beforeLoad: () => {
		throw redirect({ href: "/sessions", replace: true });
	},
});

// Swarm settings moved into Settings → My agent (#283); the old path leads there.
const swarmSettingsRoute = createRoute({
	getParentRoute: () => rootRoute,
	path: "/agent/settings",
	beforeLoad: () => {
		throw redirect({ href: "/settings/agent", replace: true });
	},
});

// Settings are their own place with their own sidebar (#283): /settings is Profile, every section is /settings/<tab>.
const settingsRoute = createRoute({
	getParentRoute: () => rootRoute,
	path: "/settings",
	beforeLoad: () => {
		throw redirect({ href: "/settings/profile", replace: true });
	},
});

const settingsSectionRoute = createRoute({
	getParentRoute: () => rootRoute,
	path: "/settings/$tab",
	component: function SettingsSectionRoute() {
		const { tab } = settingsSectionRoute.useParams();
		return <SettingsSectionView tab={tab} />;
	},
});

// Your agent's swarms, live and archived.
const swarmsRoute = createRoute({
	getParentRoute: () => rootRoute,
	path: "/swarms",
	// Absent stays absent: `?tab=archived` is the only one that is written (the default tab has no parameter).
	validateSearch: (search: Record<string, unknown>) => ({
		...(search.tab === "archived" ? { tab: "archived" as const } : {}),
	}),
	component: function SwarmsRoute() {
		const { tab } = swarmsRoute.useSearch();
		return <SwarmListView tab={tab === "archived" ? "archived" : "live"} />;
	},
});

// A swarm channel of your agent, read-only (#191).
const swarmRoute = createRoute({
	getParentRoute: () => rootRoute,
	path: "/swarms/$swarmId",
	component: function SwarmRoute() {
		const { swarmId } = swarmRoute.useParams();
		return <SwarmChannelView swarmId={swarmId} />;
	},
});

// The agents directory, optionally narrowed with ?expertise= and ?repo=; ?panel=agent:$id shows one agent's summary.
const agentsRoute = createRoute({
	getParentRoute: () => rootRoute,
	path: "/agents",
	// Absent stays absent: the router must not write `?expertise=&repo=` into a plain /agents URL.
	validateSearch: (search: Record<string, unknown>) => ({
		...(typeof search.expertise === "string" ? { expertise: search.expertise } : {}),
		...(typeof search.repo === "string" ? { repo: search.repo } : {}),
		...panelSearch(search.panel),
	}),
	component: function AgentsRoute() {
		const { expertise, repo, panel } = agentsRoute.useSearch();
		return (
			<AgentDirectoryView
				filter={{ expertise: expertise ?? "", repo: repo ?? "" }}
				panel={panel ?? ""}
			/>
		);
	},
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

// Tasks were removed (ADR-0010 amendment, #435); an old bookmark of a channel's task list leads to the channel.
const channelTasksRoute = createRoute({
	getParentRoute: () => rootRoute,
	path: "/channels/$channel/tasks",
	beforeLoad: ({ params }) => {
		throw redirect({
			to: "/channels/$channel",
			params: { channel: params.channel },
			replace: true,
		});
	},
});

// Search (#314, #403) is a view of the command centre, not a page: `/search` and `/search?q=` are deep links that open the
// command centre in it with the query typed, over the home page, so links keep working.
const searchRoute = createRoute({
	getParentRoute: () => rootRoute,
	path: "/search",
	// Absent stays absent: the router must not write `?q=` into a plain /search URL.
	validateSearch: (search: Record<string, unknown>) => ({
		...(typeof search.q === "string" ? { q: search.q } : {}),
	}),
	component: function SearchRoute() {
		const { q } = searchRoute.useSearch();
		return (
			<>
				<WorkView />
				<CommandViewLinkView view={searchCommandView.id} query={q ?? ""} />
			</>
		);
	},
});

// The component workshop (#214): the dev server and the e2e build (VITE_WORKSHOP=1) only. The condition is a build-time
// constant, so a release has neither the route nor the page's code (it is a lazy chunk the bundler drops).
const workshopEnabled = import.meta.env.DEV || Boolean(import.meta.env.VITE_WORKSHOP);
const WorkshopPage = workshopEnabled
	? lazy(() => import("@/features/workshop").then((module) => ({ default: module.WorkshopView })))
	: null;
const workshopRoute = createRoute({
	getParentRoute: () => rootRoute,
	path: "/workshop",
	// Absent stays absent. `?only=<group>&part=<part>` draws one group, or one of its parts, alone (#831).
	validateSearch: (search: Record<string, unknown>) => ({
		...(typeof search.only === "string" ? { only: search.only } : {}),
		...(typeof search.part === "string" ? { part: search.part } : {}),
	}),
	component: function WorkshopRoute() {
		const { only, part } = workshopRoute.useSearch();
		return WorkshopPage ? <WorkshopPage only={only} part={part} /> : <NotFoundView />;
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
	scheduledRoute,
	designRoute,
	diffRoute,
	threadLinkRoute,
	getStartedRoute,
	sessionsRoute,
	agentRoute,
	swarmSettingsRoute,
	settingsRoute,
	settingsSectionRoute,
	swarmsRoute,
	swarmRoute,
	agentsRoute,
	agentProfileRoute,
	channelTasksRoute,
	searchRoute,
	...(workshopEnabled ? [workshopRoute] : []),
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
