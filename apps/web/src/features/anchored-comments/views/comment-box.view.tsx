import { translate } from "@/core/i18n/translate";
import { Button } from "@/shared/ui/button";
import { fieldClass } from "@/shared/ui/field-styles";
import { KeyCaps } from "@/shared/ui/key-caps";
import { Textarea } from "@/shared/ui/textarea";
import type { CommentBoxViewModel, DiffCommentHandlers } from "../types/anchored-comments.types";

const askKeys = ["⌘↵"];

/**
 * The box under the line being commented on (#444): the words, then "Ask my agent about this" (`⌘↵`, mentions your own
 * agent; no words asks it to explain the line) or "Comment" (no mention, wakes nobody; needs words). `Esc` gives it up.
 */
export function CommentBoxView({
	box,
	handlers,
}: {
	box: CommentBoxViewModel;
	handlers: Pick<
		DiffCommentHandlers,
		"onChangeDraft" | "onFocusBox" | "onAsk" | "onComment" | "onCancel"
	>;
}) {
	return (
		<section
			aria-label={box.title}
			data-comment-box
			className="my-1 flex flex-col gap-2 rounded-panel border border-focus bg-surface p-2 text-ink shadow-overlay"
		>
			<p className="text-ink-muted text-xs">{box.title}</p>
			<Textarea
				aria-label={translate("anchored.box.field")}
				placeholder={translate("anchored.box.placeholder")}
				value={box.draft}
				rows={3}
				grow
				readOnly={box.sending}
				// Focus it when it opens (while it is empty); typing must not move the caret.
				caret={box.draft === "" ? 0 : null}
				onChange={(event) => handlers.onChangeDraft(event.target.value)}
				onFocus={() => handlers.onFocusBox(true)}
				onBlur={() => handlers.onFocusBox(false)}
				className={`${fieldClass} max-h-48 min-h-16 resize-none`}
			/>
			{box.error && (
				<p role="alert" className="text-danger text-xs">
					{box.error}
				</p>
			)}
			<div className="flex flex-wrap items-center gap-2">
				<Button
					variant="primary"
					disabled={box.sending}
					onClick={handlers.onAsk}
					className="max-md:min-h-11"
				>
					{box.sending ? translate("anchored.box.sending") : translate("anchored.box.ask")}
					{!box.sending && <KeyCaps keys={askKeys} className="max-md:hidden" />}
				</Button>
				<Button
					disabled={box.sending || !box.canComment}
					onClick={handlers.onComment}
					className="max-md:min-h-11"
				>
					{translate("anchored.box.comment")}
				</Button>
				<Button
					variant="ghost"
					disabled={box.sending}
					onClick={handlers.onCancel}
					className="max-md:min-h-11"
				>
					{translate("anchored.box.cancel")}
				</Button>
			</div>
		</section>
	);
}
