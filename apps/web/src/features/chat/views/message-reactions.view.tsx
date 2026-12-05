import { translate } from "@/core/i18n/translate";
import { cx } from "@/shared/lib/cx";
import { Icon } from "@/shared/ui/icon";
import { Tooltip } from "@/shared/ui/tooltip";
import type { MessageViewModel, ReactionHandlers } from "../types/message.types";

const chipClass =
	"inline-flex items-center gap-1 rounded-full border px-2 py-0.5 text-xs transition-colors " +
	"focus-visible:outline-2 focus-visible:outline-focus focus-visible:outline-offset-2";

/**
 * The reactions on a message (#359): a compact row under it, one chip per emoji with its count (yours is marked and
 * pressed; clicking it takes your reaction back, clicking another adds yours). Who reacted shows on hover and focus.
 */
export function MessageReactionsView({
	message,
	handlers,
}: {
	message: MessageViewModel;
	handlers: ReactionHandlers;
}) {
	if (message.reactions.length === 0) {
		return null;
	}
	return (
		<ul aria-label={translate("reaction.list")} className="flex flex-wrap items-center gap-1.5">
			{message.reactions.map((reaction) => (
				<li key={reaction.emoji}>
					<Tooltip label={reaction.who}>
						<button
							type="button"
							aria-pressed={reaction.mine}
							aria-label={reaction.label}
							data-mine={reaction.mine}
							onClick={() => handlers.onReact(message.id, reaction.emoji, reaction.mine)}
							className={cx(
								chipClass,
								reaction.mine
									? "border-accent bg-accent-soft text-accent-strong"
									: "border-line bg-surface text-ink-muted hover:bg-hover hover:text-ink",
							)}
						>
							<span aria-hidden="true">{reaction.emoji}</span>
							<span aria-hidden="true">{reaction.count}</span>
						</button>
					</Tooltip>
				</li>
			))}
		</ul>
	);
}

/**
 * The "React" control at a message's top right (shown on hover and focus; `r` opens it too) and, while it is open,
 * the picker: one button per reaction. Choosing one reacts and closes it; `Esc` or leaving it closes it.
 */
export function MessageReactControlView({
	message,
	reacting,
	handlers,
}: {
	message: MessageViewModel;
	reacting: boolean;
	handlers: ReactionHandlers;
}) {
	if (message.choices.length === 0) {
		return null;
	}
	return (
		<div
			data-open={reacting}
			className={cx(
				"absolute -top-3 right-0 flex items-center rounded-control border border-line bg-surface shadow-overlay",
				"opacity-0 transition-opacity focus-within:opacity-100 group-hover:opacity-100 data-[open=true]:opacity-100",
			)}
		>
			{reacting ? (
				<div
					role="toolbar"
					aria-label={translate("reaction.choose")}
					className="flex items-center gap-0.5 p-0.5"
					onKeyDown={(event) => {
						if (event.key === "Escape") {
							event.stopPropagation();
							handlers.onClosePicker();
						}
					}}
					onBlur={(event) => {
						if (!event.currentTarget.contains(event.relatedTarget)) {
							handlers.onClosePicker();
						}
					}}
				>
					{message.choices.map((choice, index) => (
						<button
							key={choice.emoji}
							type="button"
							aria-label={choice.label}
							aria-pressed={choice.mine}
							title={choice.label}
							// biome-ignore lint/a11y/noAutofocus: the picker was just opened by the person, focus belongs in it
							autoFocus={index === 0}
							onClick={() => handlers.onReact(message.id, choice.emoji, choice.mine)}
							className={cx(
								"rounded-control px-1.5 py-0.5 text-base hover:bg-hover",
								"focus-visible:outline-2 focus-visible:outline-focus focus-visible:-outline-offset-2",
								choice.mine && "bg-accent-soft",
							)}
						>
							<span aria-hidden="true">{choice.emoji}</span>
						</button>
					))}
				</div>
			) : (
				<button
					type="button"
					aria-label={translate("reaction.add")}
					title={translate("reaction.add.hint")}
					onClick={() => handlers.onPick(message.id)}
					className="rounded-control p-1.5 text-ink-muted hover:bg-hover hover:text-ink focus-visible:outline-2 focus-visible:outline-focus focus-visible:-outline-offset-2"
				>
					<Icon name="react" />
				</button>
			)}
		</div>
	);
}
