import { translate } from "@/core/i18n/translate";
import { Icon } from "@/shared/ui/icon";
import { Menu } from "@/shared/ui/menu";

/**
 * The channel header's menu (#522): "Repo…" opens the command centre in the channel's repo view, the same action as
 * `⌘K` in a channel.
 */
export function ChannelMenuView({
	label,
	onChooseRepo,
}: {
	label: string;
	onChooseRepo: () => void;
}) {
	return (
		<Menu
			trigger={
				<button
					type="button"
					aria-label={label}
					className="shrink-0 rounded-control p-1 text-ink-muted hover:bg-hover hover:text-ink focus-visible:outline-2 focus-visible:outline-focus"
				>
					<Icon name="more" className="size-3.5" />
				</button>
			}
			items={[{ id: "repo", label: translate("channel.menu.repo"), onSelect: onChooseRepo }]}
		/>
	);
}
