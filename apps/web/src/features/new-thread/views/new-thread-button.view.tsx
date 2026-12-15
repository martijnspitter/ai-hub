import { translate } from "@/core/i18n/translate";
import { cx } from "@/shared/lib/cx";
import { Button } from "@/shared/ui/button";
import { Icon } from "@/shared/ui/icon";
import { useNewThreadButton } from "../use-cases/use-new-thread-button.use-case";

/** The key that starts a thread in a channel (`newThread.open`). */
const newThreadKey = "C";

/** The button that opens the form, in the channel's header, with its key; the key caps only where a keyboard is. */
export function NewThreadButtonView({
	narrow = false,
	expanded,
	onClick,
}: {
	narrow?: boolean;
	/** The form is open: the button says so. */
	expanded?: boolean;
	onClick?: () => void;
}) {
	return (
		<Button
			variant="primary"
			data-testid="new-thread-button"
			aria-label={translate("newThread.button")}
			title={translate("newThread.key.hint", { key: newThreadKey })}
			{...(expanded !== undefined ? { "aria-expanded": expanded } : {})}
			{...(onClick ? { onClick } : {})}
			className={cx(narrow && "min-h-11")}
		>
			<Icon name="plus" />
			{translate("newThread.button")}
			{!narrow && (
				<kbd className="rounded-control bg-accent-ink/20 px-1.5 font-mono text-xs">
					{newThreadKey}
				</kbd>
			)}
		</Button>
	);
}

/** The channel header's New thread button (#769): it opens the form, as the key `C` does. */
export function NewThreadHeaderButtonView({
	channel,
	narrow = false,
}: {
	channel: string;
	narrow?: boolean;
}) {
	const { viewModel, handlers } = useNewThreadButton(channel);
	return (
		<NewThreadButtonView narrow={narrow} expanded={viewModel.open} onClick={handlers.onOpen} />
	);
}
