import { translate } from "@/core/i18n/translate";
import { Input } from "@/shared/ui/input";
import { ReferenceTag } from "@/shared/ui/reference-tag";
import { Select } from "@/shared/ui/select";
import type { FormFieldViewModel, ReferenceOptionViewModel } from "../types/extensions.types";

// On a phone every control is at least 44px tall (docs/design/04 §10a).
const pickClass =
	"flex w-full flex-col items-start gap-0.5 rounded-control border border-line px-3 py-2 text-left hover:bg-hover focus-visible:outline-2 focus-visible:outline-focus aria-pressed:border-accent-strong aria-pressed:bg-selected max-md:min-h-11";

/**
 * The thread's pull requests and issues a reference argument takes (#732), each with its state and CI as the Overview
 * shows them; picking one fills the field (and runs a command with no other argument). Still reading, or none: it says so,
 * and a typed one works either way.
 */
function ReferencePicks({
	label,
	note,
	references,
	onPick,
}: {
	label: string;
	note: string;
	references: readonly ReferenceOptionViewModel[];
	onPick: (value: string) => void;
}) {
	if (note !== "") {
		return (
			<p
				role="status"
				className="rounded-control bg-surface-sunken px-3 py-2 text-ink-muted text-sm"
			>
				{note}
			</p>
		);
	}
	return (
		<ul aria-label={label} className="flex flex-col gap-1">
			{references.map((ref) => (
				<li key={ref.value}>
					<button
						type="button"
						aria-pressed={ref.selected}
						onClick={() => onPick(ref.value)}
						className={pickClass}
					>
						<span className="flex flex-wrap items-center gap-x-2 gap-y-1">
							<ReferenceTag tag={ref.tag} itemKey={ref.itemKey} />
						</span>
						{ref.title && <span className="text-ink-muted text-xs">{ref.title}</span>}
					</button>
				</li>
			))}
		</ul>
	);
}

/**
 * The fields of a command's arguments (#668): a field per declared argument (text, a choice with its default, a pull
 * request or issue to pick or type), each with its required mark, its description and what is wrong with it. The command
 * centre's form and the New thread form (#769) draw them with this; each owns the buttons and the state.
 */
export function ArgumentFieldsView({
	fields,
	onChange,
	onPick,
	focusFirst = true,
}: {
	fields: readonly FormFieldViewModel[];
	onChange: (id: string, value: string) => void;
	onPick: (id: string, value: string) => void;
	/** The first text field takes the focus when it appears: the command centre's form wants it, a dialog has its own. */
	focusFirst?: boolean;
}) {
	return (
		<>
			{fields.map((field, index) => (
				<div key={field.id} className="flex flex-col gap-1 text-sm">
					<label htmlFor={`arg-${field.id}`} className="flex items-baseline gap-2 font-medium">
						<span>{field.label}</span>
						{field.required && (
							<span className="font-normal text-ink-muted text-xs">
								{translate("extensions.form.requiredMark")}
							</span>
						)}
					</label>
					{field.kind === "reference" && (
						<ReferencePicks
							label={translate("extensions.form.references.list", { name: field.label })}
							note={field.referencesNote}
							references={field.references}
							onPick={(value) => onPick(field.id, value)}
						/>
					)}
					{field.kind === "reference" && (
						<span className="text-ink-muted text-xs">
							{translate("extensions.form.references.typed")}
						</span>
					)}
					{field.kind === "choice" ? (
						<Select
							aria-label={field.label}
							placeholder={translate("extensions.form.choose")}
							options={field.options}
							value={field.value}
							onValueChange={(value) => onChange(field.id, value)}
						/>
					) : (
						<Input
							id={`arg-${field.id}`}
							type="text"
							inputMode={field.kind === "number" ? "numeric" : "text"}
							autoFocus={focusFirst && index === 0}
							placeholder={
								field.kind === "reference"
									? translate("extensions.form.references.placeholder")
									: undefined
							}
							autoComplete="off"
							value={field.value}
							aria-invalid={field.error !== ""}
							aria-describedby={field.error !== "" ? `arg-${field.id}-error` : undefined}
							onChange={(event) => onChange(field.id, event.target.value)}
						/>
					)}
					{field.description !== "" && (
						<span className="text-ink-muted text-xs">{field.description}</span>
					)}
					{field.error !== "" && (
						<span id={`arg-${field.id}-error`} role="alert" className="text-danger text-xs">
							{field.error}
						</span>
					)}
				</div>
			))}
		</>
	);
}
