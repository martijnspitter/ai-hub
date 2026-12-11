import { Icon } from "@/shared/ui/icon";
import { useSpaceStar } from "../use-cases/use-space-star.use-case";

/** The star toggle of a space (channel or direct conversation), in its header. */
export function SpaceStarView({
	spaceId,
	label,
	kind,
}: {
	spaceId: string;
	label: string;
	kind: "channel" | "direct";
}) {
	const { viewModel, handlers } = useSpaceStar(spaceId, label, kind);
	return (
		<button
			type="button"
			aria-label={viewModel.label}
			aria-pressed={viewModel.starred}
			onClick={handlers.onToggle}
			className={
				viewModel.starred
					? "rounded-control p-1 text-accent-strong focus-visible:outline-2 focus-visible:outline-focus"
					: "rounded-control p-1 text-ink-muted hover:text-ink focus-visible:outline-2 focus-visible:outline-focus"
			}
		>
			<Icon name="star" className={viewModel.starred ? "fill-current" : ""} />
		</button>
	);
}
