import { translate } from "@/core/i18n/translate";
import { fieldClass } from "@/shared/ui/field-styles";
import { Textarea } from "@/shared/ui/textarea";

/** The "Add a note" field of an ask (#406), on its card and on its inbox item: it opens focused, below the options. */
export function AskNoteFieldView({
	text,
	maxLength,
	onChange,
}: {
	text: string;
	maxLength: number;
	onChange: (text: string) => void;
}) {
	return (
		<Textarea
			aria-label={translate("card.approval.note")}
			placeholder={translate("card.approval.notePlaceholder")}
			className={fieldClass}
			rows={2}
			grow
			autoFocus
			maxLength={maxLength}
			value={text}
			onChange={(event) => onChange(event.target.value)}
		/>
	);
}
