import { translate } from "@/core/i18n/translate";
import { CommandLink } from "@/shared/ui/command-link";
import { Icon } from "@/shared/ui/icon";
import { KeyCaps } from "@/shared/ui/key-caps";
import { useSettingsSidebar } from "../use-cases/use-settings-sidebar.use-case";

/** The sidebar of Settings mode: "Back to app", then the sections in groups. It replaces the app's sidebar. */
export function SettingsSidebarView() {
	const { viewModel, handlers } = useSettingsSidebar();
	return (
		<>
			<button
				type="button"
				onClick={handlers.onBack}
				className="flex items-center justify-between gap-2 rounded-control px-2 py-1 text-ink-muted hover:bg-hover hover:text-ink"
			>
				<span className="flex items-center gap-2">
					<Icon name="back" />
					{translate("settings.back")}
				</span>
				<KeyCaps keys={viewModel.backKeys} />
			</button>
			<nav aria-label={translate("settings.nav")} className="flex flex-col gap-4">
				{viewModel.groups.map((group) => (
					<section
						key={group.id}
						aria-labelledby={`settings-group-${group.id}`}
						className="flex flex-col gap-0.5"
					>
						<h2
							id={`settings-group-${group.id}`}
							className="px-2 font-medium text-ink-muted text-xs"
						>
							{group.title}
						</h2>
						{group.items.map((item) => (
							<CommandLink
								key={item.id}
								href={item.to}
								exact
								className="rounded-control px-2 py-1 text-ink-muted hover:bg-hover hover:text-ink"
								activeClassName="bg-selected font-medium text-ink"
							>
								{item.label}
							</CommandLink>
						))}
					</section>
				))}
			</nav>
		</>
	);
}
