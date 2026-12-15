import { markdownLabels } from "@/core/i18n/markdown-labels";
import { translate } from "@/core/i18n/translate";
import { Button } from "@/shared/ui/button";
import { IconButton } from "@/shared/ui/icon-button";
import { Input } from "@/shared/ui/input";
import { Markdown } from "@/shared/ui/markdown";
import { ReferenceTag } from "@/shared/ui/reference-tag";
import { ScrollArea } from "@/shared/ui/scroll-area";
import { Select } from "@/shared/ui/select";
import type { ReferenceOptionViewModel } from "../types/extensions.types";
import { useArgumentForm } from "../use-cases/use-argument-form.use-case";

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
							<ReferenceTag tag={ref.tag} itemKey={ref.itemKey}>
								{ref.label}
							</ReferenceTag>
						</span>
						{ref.title && <span className="text-ink-muted text-xs">{ref.title}</span>}
					</button>
				</li>
			))}
		</ul>
	);
}

/**
 * The body of the command centre while an extension's command asks for its arguments (#668): a field per declared
 * argument (text, a choice with its default, required marks), and the hub's refusals on the field they are about. A hub
 * command's prompt is under "Show prompt", folded (#738); a linked command's stays on its machine.
 */
export function ArgumentFormView({ param }: { param: string }) {
	const { viewModel, handlers } = useArgumentForm(param);
	return (
		<form
			onSubmit={handlers.onSubmit}
			aria-label={viewModel.title}
			className="flex min-h-0 flex-1 flex-col"
		>
			<header className="flex items-start gap-2 border-line border-b py-3 pr-4 pl-2">
				<IconButton
					icon="chevronLeft"
					label={translate("commandCentre.back")}
					hint={translate("commandCentre.backHint")}
					onClick={handlers.onBack}
				/>
				<div className="flex min-w-0 flex-col gap-0.5">
					<p className="text-ink-muted text-xs">{viewModel.extension}</p>
					<h2 className="font-semibold text-base">{viewModel.title}</h2>
					{viewModel.description !== "" && (
						<p className="text-ink-muted text-sm">{viewModel.description}</p>
					)}
				</div>
			</header>
			<ScrollArea className="flex-1" viewportClassName="flex flex-col gap-4 px-4 py-4">
				{viewModel.needsThread && (
					<p role="status" className="rounded-control bg-surface-sunken px-3 py-2 text-sm">
						{translate("extensions.form.needsThread")}
					</p>
				)}
				{viewModel.fields.map((field, index) => (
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
								onPick={(value) => handlers.onPick(field.id, value)}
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
								onValueChange={(value) => handlers.onChange(field.id, value)}
							/>
						) : (
							<Input
								id={`arg-${field.id}`}
								type="text"
								inputMode={field.kind === "number" ? "numeric" : "text"}
								autoFocus={index === 0}
								placeholder={
									field.kind === "reference"
										? translate("extensions.form.references.placeholder")
										: undefined
								}
								autoComplete="off"
								value={field.value}
								aria-invalid={field.error !== ""}
								aria-describedby={field.error !== "" ? `arg-${field.id}-error` : undefined}
								onChange={(event) => handlers.onChange(field.id, event.target.value)}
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
				{viewModel.prompt !== "" && (
					<details data-testid="command-prompt" className="group text-sm">
						<summary className="cursor-pointer rounded-control text-ink-muted hover:text-ink focus-visible:outline-2 focus-visible:outline-focus max-md:min-h-11">
							{translate("extensions.form.showPrompt")}
						</summary>
						<div className="mt-2 flex flex-col gap-2 rounded-control border border-line bg-surface-sunken px-3 py-2">
							<p className="text-ink-muted text-xs">{translate("extensions.form.promptNote")}</p>
							<Markdown body={viewModel.prompt} labels={markdownLabels()} />
						</div>
					</details>
				)}
				{viewModel.refusal && (
					<p role="alert" className="text-danger text-sm">
						{viewModel.refusal}
					</p>
				)}
			</ScrollArea>
			<footer className="flex items-center justify-end gap-2 border-line border-t px-4 py-3">
				<Button onClick={handlers.onCancel}>{translate("common.cancel")}</Button>
				<Button type="submit" variant="primary" disabled={!viewModel.canRun}>
					{translate("extensions.form.run")}
				</Button>
			</footer>
		</form>
	);
}
