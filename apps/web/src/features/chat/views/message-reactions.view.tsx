import { translate } from "@/core/i18n/translate";
import { cx } from "@/shared/lib/cx";
import { Icon } from "@/shared/ui/icon";
import { Tooltip } from "@/shared/ui/tooltip";
import type { MessageViewModel, ReactionHandlers } from "../types/message.types";

const chipClass =
	"inline-flex items-center gap-1 rounded-full border px-2 py-0.5 text-xs transition-colors " +
	"focus-visible:outline-2 focus-visible:outline-focus focus-visible:outline-offset-2";

/**
 * The reactions row under a message (#359, #398): one chip per emoji with its count (yours is marked and pressed;
 * clicking it takes your reaction back, clicking another adds yours; who reacted shows on hover and focus), and at the
 * end of the row the add-reaction control. The control shows on hover and focus of the message, always when the message
 * has reactions and always on touch screens; `r` opens the picker too, anchored at it.
 */
export function MessageReactionsView({
	message,
	reacting,
	handlers,
}: {
	message: MessageViewModel;
	reacting: boolean;
	handlers: ReactionHandlers;
}) {
	if (message.reactions.length === 0 && message.choices.length === 0) {
		return null;
	}
	return (
		<div className="flex flex-wrap items-center gap-1.5">
			<ReactionChipsView message={message} handlers={handlers} />
			<MessageReactControlView message={message} reacting={reacting} handlers={handlers} />
		</div>
	);
}

function ReactionChipsView({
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
 * The "React" control at the end of the reactions row and, while it is open, the picker in its place: one button per
 * reaction. Choosing one reacts and closes it; `Esc` or leaving it closes it.
 */
function MessageReactControlView({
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
			data-has-reactions={message.reactions.length > 0}
			className={cx(
				"flex items-center rounded-control border border-line bg-surface",
				"opacity-0 transition-opacity focus-within:opacity-100 group-hover:opacity-100 pointer-coarse:opacity-100",
				"data-[has-reactions=true]:opacity-100 data-[open=true]:opacity-100",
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
