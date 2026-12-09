import { cx } from "@/shared/lib/cx";
import { Icon } from "@/shared/ui/icon";
import { Menu } from "@/shared/ui/menu";
import type { NotifyViewModel } from "../types/notify.types";

const icons = { normal: "bell", muted: "bellOff", following: "bellRing" } as const;

/**
 * Mute and follow, as a menu behind a bell (#295): the icon shows the mode (bell, crossed bell, ringing bell). Its
 * entries run the same actions as the keys and `⌘K`. `revealOnHover` hides the trigger until the row is hovered or focused (the sidebar's).
 */
export function NotifyMenuView({
	notify,
	onToggleMute,
	onToggleFollow,
	revealOnHover = false,
}: {
	notify: NotifyViewModel;
	onToggleMute: () => void;
	onToggleFollow: () => void;
	revealOnHover?: boolean;
}) {
	return (
		<Menu
			trigger={
				<button
					type="button"
					aria-label={notify.triggerLabel}
					title={notify.hint}
					data-notify={notify.mode}
					className={cx(
						"shrink-0 rounded-control p-1 hover:bg-hover hover:text-ink focus-visible:outline-2 focus-visible:outline-focus",
						notify.mode === "normal" ? "text-ink-muted" : "text-accent-strong",
						revealOnHover &&
							"opacity-0 focus-visible:opacity-100 group-hover:opacity-100 data-[popup-open]:opacity-100",
					)}
				>
					<Icon name={icons[notify.mode]} className="size-3.5" />
				</button>
			}
			items={[
				{
					id: "mute",
					label: notify.muteLabel,
					keys: notify.muteKeys,
					onSelect: onToggleMute,
				},
				{
					id: "follow",
					label: notify.followLabel,
					keys: notify.followKeys,
					onSelect: onToggleFollow,
				},
			]}
		/>
	);
}
