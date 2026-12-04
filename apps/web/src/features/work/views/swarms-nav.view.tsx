import { translate } from "@/core/i18n/translate";
import { paths } from "@/shared/lib/paths";
import { CommandLink } from "@/shared/ui/command-link";
import { NavSection } from "@/shared/ui/nav-section";
import { useSwarmsNav } from "../use-cases/use-swarms-nav.use-case";

const rowClass =
	"block truncate rounded-control px-2 py-1 text-ink-muted hover:bg-hover hover:text-ink";
const moreClass =
	"block rounded-control px-2 py-1 text-ink-muted text-xs hover:bg-hover hover:text-ink";

/** The sidebar's live swarms, nested (indented) under your agent. Nothing while none is at work. */
export function SwarmsNavView() {
	const { viewModel, handlers } = useSwarmsNav();
	if (!viewModel.visible) {
		return null;
	}
	return (
		<NavSection
			className="ml-4"
			title={translate("nav.swarms")}
			foldLabel={translate("nav.fold", { section: translate("nav.swarms") })}
			folded={viewModel.folded}
			onToggle={handlers.onToggleSection}
		>
			<ul aria-label={translate("nav.swarms")} className="flex flex-col gap-0.5">
				{viewModel.shown.map((swarm) => (
					<li key={swarm.id}>
						<CommandLink
							href={paths.swarm(swarm.id)}
							className={rowClass}
							activeClassName="bg-selected font-medium text-ink"
						>
							{swarm.title}
						</CommandLink>
					</li>
				))}
			</ul>
			{viewModel.moreLabel && (
				<CommandLink href={paths.swarms} className={moreClass}>
					{viewModel.moreLabel}
				</CommandLink>
			)}
		</NavSection>
	);
}
