import { translate } from "@/core/i18n/translate";
import { cx } from "@/shared/lib/cx";
import { Icon } from "@/shared/ui/icon";
import { useChannelRepoTag } from "../use-cases/use-channel-repo-tag.use-case";

/**
 * The channel's repo as a quiet tag after its title (#604): the `repo` icon and `owner/name`; a click opens the repo
 * picker. Without a repo a muted "No repo · Set repo" for members, nothing for a viewer who can't set one.
 */
export function ChannelRepoTagView({
	channelId,
	repo,
	canSet,
	removed,
}: {
	channelId: string;
	repo: string;
	canSet: boolean;
	removed: boolean;
}) {
	const { viewModel, handlers } = useChannelRepoTag(channelId, repo, canSet, removed);
	if (!viewModel) {
		return null;
	}
	return (
		<button
			type="button"
			aria-label={viewModel.ariaLabel}
			title={viewModel.hint}
			data-testid="channel-repo-tag"
			data-repo={viewModel.repo}
			data-removed={viewModel.removed ? "true" : undefined}
			onClick={handlers.onChoose}
			className={cx(
				"flex min-w-0 items-center gap-1 rounded-control border border-line px-2 py-0.5 text-xs hover:bg-hover hover:text-ink focus-visible:outline-2 focus-visible:outline-focus",
				viewModel.repo ? "text-ink-muted" : "text-ink-muted/80 border-dashed",
			)}
		>
			<Icon name="repo" className="size-3 shrink-0" />
			<span className={cx("truncate", viewModel.removed && "line-through")}>{viewModel.label}</span>
			{viewModel.removed && (
				<span data-testid="channel-repo-removed" className="shrink-0 italic">
					{translate("repos.removed")}
				</span>
			)}
		</button>
	);
}
