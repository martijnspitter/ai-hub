import { Icon } from "@/shared/ui/icon";
import { useChannelFold } from "../use-cases/use-channel-fold.use-case";

/** The chevron before a channel's name in the sidebar: shows or hides the channel's threads under it (#553). */
export function ChannelFoldToggleView({
	channel,
}: {
	channel: { spaceId: string; label: string };
}) {
	const { viewModel, handlers } = useChannelFold(channel);
	return (
		<button
			type="button"
			aria-label={viewModel.label}
			aria-expanded={viewModel.unfolded}
			onClick={handlers.onToggle}
			className="rounded-control p-1 text-ink-muted hover:text-ink focus-visible:outline-2 focus-visible:outline-focus"
		>
			<Icon name={viewModel.unfolded ? "chevronDown" : "chevronRight"} className="size-3" />
		</button>
	);
}
