import { translate } from "@/core/i18n/translate";
import { Icon } from "@/shared/ui/icon";
import { Menu } from "@/shared/ui/menu";
import { useComposerRepo } from "../use-cases/use-composer-repo.use-case";

/** The composer's options menu (#604), next to the editor: "Start in another repo…" (`composer.chooseRepo`, `⌘⇧G`). */
export function ComposerRepoMenuView({
	scope,
	chosen,
	current,
}: {
	scope: string;
	chosen: string;
	current: string;
}) {
	const { viewModel, handlers } = useComposerRepo(scope, chosen, current);
	return (
		<Menu
			trigger={
				<button
					type="button"
					aria-label={translate("repos.composerMenu.label")}
					className="shrink-0 self-end rounded-control p-2 text-ink-muted hover:bg-hover hover:text-ink focus-visible:outline-2 focus-visible:outline-focus"
				>
					<Icon name="more" className="size-4" />
				</button>
			}
			items={[
				{
					id: "repo",
					label: translate("repos.composerMenu.repo"),
					keys: viewModel.keys,
					onSelect: handlers.onChoose,
				},
			]}
		/>
	);
}
