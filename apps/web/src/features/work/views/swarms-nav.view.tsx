import { translate } from "@/core/i18n/translate";
import { paths } from "@/shared/lib/paths";
import { CommandLink } from "@/shared/ui/command-link";
import { NavRow, navRowControl } from "@/shared/ui/nav-row";
import { NavSection } from "@/shared/ui/nav-section";
import { useSwarmsNav } from "../use-cases/use-swarms-nav.use-case";

/** The sidebar's live swarms, nested (indented) under your agent. Nothing while none is at work. */
export function SwarmsNavView() {
	const { viewModel, handlers } = useSwarmsNav();
	if (!viewModel.visible) {
		return null;
	}
	return (
		<NavSection
			level={1}
			title={translate("nav.swarms")}
			foldLabel={translate("nav.fold", { section: translate("nav.swarms") })}
			folded={viewModel.folded}
			onToggle={handlers.onToggleSection}
		>
			<ul aria-label={translate("nav.swarms")} className="flex flex-col gap-0.5">
				{viewModel.shown.map((swarm) => (
					<li key={swarm.id}>
						<NavRow level={2}>
							<CommandLink href={paths.swarm(swarm.id)} className={navRowControl}>
								{swarm.title}
							</CommandLink>
						</NavRow>
					</li>
				))}
			</ul>
			{viewModel.moreLabel && (
				<NavRow level={2} className="text-xs">
					<CommandLink href={paths.swarms} className={navRowControl}>
						{viewModel.moreLabel}
					</CommandLink>
				</NavRow>
			)}
		</NavSection>
	);
}
