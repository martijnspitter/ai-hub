import type { ChangeEvent, FormEvent } from "react";
import { translate } from "@/core/i18n/translate";
import { Button } from "@/shared/ui/button";
import { CommandLink } from "@/shared/ui/command-link";
import { Input } from "@/shared/ui/input";
import { SettingsCard } from "@/shared/ui/settings-card";
import type { OrgFormViewModel, OrgListId } from "../types/org.types";
import { ChipListView } from "./chip-list.view";
import { OrgSourceView } from "./org-source.view";

export interface OrgFormHandlers {
	readonly onNameChange: (event: ChangeEvent<HTMLInputElement>) => void;
	readonly onInputChange: (id: OrgListId, value: string) => void;
	readonly onAdd: (id: OrgListId) => void;
	readonly onRemove: (id: OrgListId, value: string) => void;
	readonly onSubmit: (event: FormEvent<HTMLFormElement>) => void;
}

/**
 * The form of Settings → Hub → Org: the name, the two lists of who may join, what the hub said about them, Save. Pure over
 * a view model, so the workshop draws it with samples.
 */
export function OrgFormView({
	form,
	handlers,
	idPrefix = "org",
}: {
	form: OrgFormViewModel;
	handlers: OrgFormHandlers;
	/** Makes the name field's id unique when several forms are on one page (the workshop). */
	idPrefix?: string;
}) {
	return (
		<SettingsCard
			wide
			title={translate("org.settings.title")}
			description={translate("org.settings.description")}
		>
			<form className="flex flex-col gap-5" onSubmit={handlers.onSubmit}>
				<div className="flex flex-col gap-1">
					<div className="flex flex-wrap items-center justify-between gap-x-3 gap-y-1">
						<label htmlFor={`${idPrefix}-name`} className="font-medium text-sm">
							{translate("org.name.label")}
						</label>
						<OrgSourceView source={form.name.source} />
					</div>
					<Input
						id={`${idPrefix}-name`}
						type="text"
						name="org_name"
						maxLength={form.name.maxLength}
						placeholder={translate("org.name.placeholder")}
						autoComplete="off"
						aria-invalid={form.name.problem !== null}
						value={form.name.value}
						onChange={handlers.onNameChange}
					/>
					<span className="text-ink-muted text-xs">{translate("org.name.hint")}</span>
					{form.name.problem && <p className="text-danger text-xs">{form.name.problem}</p>}
				</div>
				<div className="flex flex-col gap-4">
					<div className="flex flex-col gap-1">
						<h3 className="font-semibold text-base">{translate("org.joining.title")}</h3>
						<p className="text-ink-muted text-sm">{translate("org.joining.description")}</p>
					</div>
					{[form.domains, form.emails].map((list) => (
						<ChipListView
							key={list.id}
							list={list}
							onInputChange={(value) => handlers.onInputChange(list.id, value)}
							onAdd={() => handlers.onAdd(list.id)}
							onRemove={(value) => handlers.onRemove(list.id, value)}
						/>
					))}
				</div>
				{form.openNotice && (
					<p
						className="rounded-panel border border-line bg-surface-sunken p-3 text-sm"
						role="status"
					>
						{form.openNotice}
					</p>
				)}
				{form.unmatched && (
					<p
						className="flex flex-wrap items-center gap-x-2 rounded-panel border border-warning bg-warning-soft p-3 text-sm"
						role="status"
					>
						<span>{form.unmatched.text}</span>
						<CommandLink href={form.unmatched.href} className="text-accent-strong hover:underline">
							{form.unmatched.linkLabel}
						</CommandLink>
					</p>
				)}
				{form.failure && (
					<div className="flex flex-col gap-0.5 text-danger text-sm" role="alert">
						<p className="font-medium">{form.failure.message}</p>
						{form.failure.hint && <p>{form.failure.hint}</p>}
					</div>
				)}
				<div>
					<Button type="submit" variant="primary" disabled={!form.canSave}>
						{form.saving ? translate("org.saving") : translate("org.save")}
					</Button>
				</div>
			</form>
		</SettingsCard>
	);
}
