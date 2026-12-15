import { markdownLabels } from "@/core/i18n/markdown-labels";
import { translate } from "@/core/i18n/translate";
import { Button } from "@/shared/ui/button";
import { IconButton } from "@/shared/ui/icon-button";
import { Markdown } from "@/shared/ui/markdown";
import { ScrollArea } from "@/shared/ui/scroll-area";
import { useArgumentForm } from "../use-cases/use-argument-form.use-case";
import { ArgumentFieldsView } from "./argument-fields.view";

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
				<ArgumentFieldsView
					fields={viewModel.fields}
					onChange={handlers.onChange}
					onPick={handlers.onPick}
				/>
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
