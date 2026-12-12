import { translate } from "@/core/i18n/translate";
import { Button } from "@/shared/ui/button";
import { IconButton } from "@/shared/ui/icon-button";
import { Input } from "@/shared/ui/input";
import { Select } from "@/shared/ui/select";
import { useArgumentForm } from "../use-cases/use-argument-form.use-case";

/**
 * The body of the command centre while an extension's command asks for its arguments (#668): a field per declared
 * argument (text, a choice with its default, required marks), and the hub's refusals on the field they are about.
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
			<div className="flex min-h-0 flex-1 flex-col gap-4 overflow-y-auto px-4 py-4">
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
				{viewModel.refusal && (
					<p role="alert" className="text-danger text-sm">
						{viewModel.refusal}
					</p>
				)}
			</div>
			<footer className="flex items-center justify-end gap-2 border-line border-t px-4 py-3">
				<Button onClick={handlers.onCancel}>{translate("common.cancel")}</Button>
				<Button type="submit" variant="primary" disabled={!viewModel.canRun}>
					{translate("extensions.form.run")}
				</Button>
			</footer>
		</form>
	);
}
