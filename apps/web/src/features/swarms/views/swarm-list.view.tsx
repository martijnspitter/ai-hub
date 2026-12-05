import { translate } from "@/core/i18n/translate";
import { Button } from "@/shared/ui/button";
import { CommandLink } from "@/shared/ui/command-link";
import { Tabs } from "@/shared/ui/tabs";
import type { SwarmListTab } from "../types/swarms.types";
import { useSwarmList } from "../use-cases/use-swarm-list.use-case";

const liveTab: SwarmListTab = "live";
const archivedTab: SwarmListTab = "archived";

interface RowViewModel {
	readonly id: string;
	readonly title: string;
	readonly href: string;
	readonly summary: string;
}

function Group({ title, empty, rows }: { title: string; empty: string; rows: RowViewModel[] }) {
	return (
		<section aria-label={title} className="flex flex-col gap-2">
			<h2 className="font-medium text-ink-muted text-sm">{title}</h2>
			{rows.length === 0 ? (
				<p className="text-ink-muted text-sm">{empty}</p>
			) : (
				<ul className="flex flex-col gap-1">
					{rows.map((row) => (
						<li key={row.id}>
							<CommandLink
								href={row.href}
								className="flex items-center justify-between gap-3 rounded-control px-3 py-2 hover:bg-hover"
							>
								<span className="truncate font-medium">{row.title}</span>
								<span className="shrink-0 text-ink-muted text-sm">{row.summary}</span>
							</CommandLink>
						</li>
					))}
				</ul>
			)}
		</section>
	);
}

/** Your agent's swarms: the live ones, then the archived (docs/design/05, `/swarms`). */
export function SwarmListView({ tab }: { tab: SwarmListTab }) {
	const { viewModel, handlers } = useSwarmList(tab);
	return (
		<div className="flex max-w-4xl flex-col gap-6">
			<header className="flex flex-col gap-1">
				<h1 className="font-semibold text-2xl">{translate("swarms.list.title")}</h1>
				<p className="text-ink-muted text-sm">{translate("swarms.list.description")}</p>
			</header>
			{viewModel.status === "loading" && (
				<p className="text-ink-muted">{translate("swarms.loading")}</p>
			)}
			{viewModel.status === "failed" && (
				<div className="flex items-center gap-3">
					<p className="text-danger">{translate("swarms.failed")}</p>
					<Button onClick={handlers.onRetry}>{translate("common.retry")}</Button>
				</div>
			)}
			{viewModel.status === "ready" && (
				<Tabs
					aria-label={translate("swarms.list.title")}
					value={viewModel.tab}
					onValueChange={handlers.onTab}
					tabs={[
						{
							value: liveTab,
							label: translate("swarms.list.live"),
							content: (
								<Group
									title={translate("swarms.list.live")}
									empty={translate("swarms.list.liveEmpty")}
									rows={viewModel.live}
								/>
							),
						},
						{
							value: archivedTab,
							label: translate("swarms.list.archived"),
							content: (
								<Group
									title={translate("swarms.list.archived")}
									empty={translate("swarms.list.archivedEmpty")}
									rows={viewModel.archived}
								/>
							),
						},
					]}
				/>
			)}
		</div>
	);
}
