import { Icon } from "@/shared/ui/icon";
import { useChannelFold } from "../use-cases/use-channel-fold.use-case";

/** The chevron before a channel's name in the sidebar: shows or hides the channel's threads under it (#553). */
export function ChannelFoldToggleView({
	channel,
}: {
	channel: { spaceId: string; rowKey: string; label: string };
}) {
	const { viewModel, handlers } = useChannelFold(channel);
	return (
		<button
			type="button"
			aria-label={viewModel.label}
			aria-expanded={viewModel.unfolded}
			onClick={handlers.onToggle}
			// In the row's 16px slot; on a phone it is 44px, centred on the slot, so it overflows without moving the grid.
			className="pointer-events-auto relative size-4 shrink-0 min-h-0 min-w-0 rounded-control text-ink-muted max-md:size-11 hover:text-ink focus-visible:outline-2 focus-visible:outline-focus"
		>
			<Icon name={viewModel.unfolded ? "chevronDown" : "chevronRight"} className="mx-auto size-3" />
		</button>
	);
}
