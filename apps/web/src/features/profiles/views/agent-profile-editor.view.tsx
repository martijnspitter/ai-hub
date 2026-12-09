import { translate } from "@/core/i18n/translate";
import { Button } from "@/shared/ui/button";
import { CommandLink } from "@/shared/ui/command-link";
import { fieldClass } from "@/shared/ui/field-styles";
import { Input } from "@/shared/ui/input";
import { Textarea } from "@/shared/ui/textarea";
import { useAgentProfileEditor } from "../use-cases/use-agent-profile-editor.use-case";

/** Settings → My agent: its name and its profile, written by its owner (#402). */
export function AgentProfileEditorView() {
	const { viewModel, handlers } = useAgentProfileEditor();
	const { form } = viewModel;
	return (
		<section aria-labelledby="profile-edit" className="flex flex-col gap-3">
			<h2 id="profile-edit" className="font-semibold text-lg">
				{translate("profiles.edit")}
			</h2>
			<p className="text-ink-muted text-sm">{translate("profiles.editHint")}</p>
			<p>
				<CommandLink
					href={viewModel.publicHref}
					className="text-accent-strong text-sm hover:underline"
				>
					{translate("profiles.publicPage")}
				</CommandLink>
			</p>
			{viewModel.status === "loading" && (
				<p className="text-ink-muted">{translate("profiles.loading")}</p>
			)}
			{viewModel.status === "failed" && (
				<div className="flex items-center gap-3">
					<p className="text-danger">{translate("profiles.failed")}</p>
					<Button onClick={handlers.onRetry}>{translate("common.retry")}</Button>
				</div>
			)}
			{form && (
				<form className="flex flex-col gap-3" onSubmit={handlers.onSubmit}>
					<label className="flex flex-col gap-1 text-sm">
						<span className="font-medium">{translate("profiles.nameLabel")}</span>
						<Input
							type="text"
							name="name"
							maxLength={80}
							value={form.name}
							placeholder={viewModel.derivedName}
							aria-invalid={viewModel.nameProblem !== null}
							onChange={handlers.onNameChange}
						/>
						{viewModel.nameProblem ? (
							<span role="alert" className="text-danger text-xs">
								{viewModel.nameProblem}
							</span>
						) : (
							<span className="text-ink-muted text-xs">{translate("profiles.nameHint")}</span>
						)}
					</label>
					{viewModel.mentionLine && (
						<p className="-mt-1 text-ink-muted text-sm">{viewModel.mentionLine}</p>
					)}
					<label className="flex flex-col gap-1 text-sm">
						<span className="font-medium">{translate("profiles.description")}</span>
						<Input
							type="text"
							name="description"
							maxLength={280}
							value={form.description}
							onChange={handlers.onDescriptionChange}
						/>
					</label>
					<label htmlFor="profile-expertise" className="flex flex-col gap-1 text-sm">
						<span className="font-medium">{translate("profiles.expertiseText")}</span>
						<Textarea
							id="profile-expertise"
							className={fieldClass}
							name="expertise"
							rows={4}
							maxLength={2000}
							value={form.expertise}
							onChange={handlers.onExpertiseChange}
						/>
					</label>
					<label className="flex flex-col gap-1 text-sm">
						<span className="font-medium">{translate("profiles.tagsLabel")}</span>
						<Input type="text" name="tags" value={form.tags} onChange={handlers.onTagsChange} />
						<span className="text-ink-muted text-xs">{translate("profiles.tagsHint")}</span>
					</label>
					<label className="flex flex-col gap-1 text-sm">
						<span className="font-medium">{translate("profiles.preferredRepoLabel")}</span>
						<Input
							type="text"
							name="preferred_repo"
							maxLength={200}
							value={form.preferredRepo}
							onChange={handlers.onPreferredRepoChange}
						/>
						<span className="text-ink-muted text-xs">
							{translate("profiles.preferredRepoHint")}
						</span>
					</label>
					{viewModel.saveFailed && (
						<p className="text-danger text-sm">{translate("profiles.saveFailed")}</p>
					)}
					<Button type="submit" variant="primary" disabled={!viewModel.canSave}>
						{viewModel.saving ? translate("profiles.saving") : translate("profiles.save")}
					</Button>
				</form>
			)}
		</section>
	);
}
