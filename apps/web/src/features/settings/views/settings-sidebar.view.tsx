import { translate } from "@/core/i18n/translate";
import { OrgNameView } from "@/features/org";
import { CommandLink } from "@/shared/ui/command-link";
import { Icon } from "@/shared/ui/icon";
import { KeyCaps } from "@/shared/ui/key-caps";
import { NavRow, navRowControl } from "@/shared/ui/nav-row";
import { ScrollArea } from "@/shared/ui/scroll-area";
import { useSettingsSidebar } from "../use-cases/use-settings-sidebar.use-case";

/** The sidebar of Settings mode: "Back to app", then the sections in groups. It replaces the app's sidebar. */
export function SettingsSidebarView() {
	const { viewModel, handlers } = useSettingsSidebar();
	return (
		<>
			<NavRow level={0} lead={<Icon name="back" />} trail={<KeyCaps keys={viewModel.backKeys} />}>
				<button type="button" onClick={handlers.onBack} className={`${navRowControl} text-left`}>
					{translate("settings.back")}
				</button>
			</NavRow>
			{/* Back stays put; the sections scroll when the window is short (#754: the sidebar itself never moves). */}
			<ScrollArea className="flex-1">
				<nav aria-label={translate("settings.nav")} className="flex flex-col gap-4">
					{viewModel.groups.map((group) => (
						<section
							key={group.id}
							aria-labelledby={`settings-group-${group.id}`}
							className="flex flex-col gap-0.5"
						>
							<NavRow level={0} className="py-1 text-xs">
								<h2 id={`settings-group-${group.id}`} className="font-medium">
									{group.id === "hub" ? <OrgNameView fallback={group.title} /> : group.title}
								</h2>
							</NavRow>
							{group.items.map((item) => (
								<NavRow key={item.id} level={1}>
									<CommandLink href={item.to} exact className={navRowControl}>
										{item.label}
									</CommandLink>
								</NavRow>
							))}
						</section>
					))}
				</nav>
			</ScrollArea>
		</>
	);
}
