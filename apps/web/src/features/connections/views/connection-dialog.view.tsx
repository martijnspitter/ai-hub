import type { ReactNode } from "react";
import { translate } from "@/core/i18n/translate";
import { Button } from "@/shared/ui/button";
import { CopyButton } from "@/shared/ui/copy-button";
import { CopyField } from "@/shared/ui/copy-field";
import { Dialog } from "@/shared/ui/dialog";
import { fieldClass } from "@/shared/ui/field-styles";
import { FilePickButton } from "@/shared/ui/file-pick-button";
import { Input } from "@/shared/ui/input";
import { ScrollArea } from "@/shared/ui/scroll-area";
import { ScrollIntoView } from "@/shared/ui/scroll-into-view";
import { Textarea } from "@/shared/ui/textarea";
import type {
	ConnectionDialogViewModel,
	ConnectionField,
	ConnectionFieldViewModel,
	ConnectionMessage,
} from "../types/connections.types";

/** The on-screen keyboard of the id fields. */
const numericMode = "numeric";

export interface ConnectionDialogHandlers {
	readonly onClose: () => void;
	readonly onFieldChange: (field: ConnectionField, value: string) => void;
	readonly onPickKey: (file: Blob) => void;
	readonly onGenerate: () => void;
	readonly onCopy: (text: string) => Promise<boolean>;
	readonly onConnect: () => void;
}

function Problem({ id, error }: { id: string; error: ConnectionMessage }) {
	return (
		<ScrollIntoView>
			<p id={id} role="alert" className="flex flex-col text-danger text-xs">
				<span>{error.message}</span>
				{error.hint && <span className="text-ink-muted">{error.hint}</span>}
			</p>
		</ScrollIntoView>
	);
}

function Field({
	field,
	children,
}: {
	field: ConnectionFieldViewModel;
	children: (invalid: boolean) => ReactNode;
}) {
	return (
		<div className="flex min-w-0 flex-col gap-1 text-sm">
			<label htmlFor={field.inputId} className="font-medium">
				{field.label}
			</label>
			{children(field.error !== null)}
			<span id={field.hintId} className="text-ink-muted text-xs">
				{field.hint}
			</span>
			{field.error && <Problem id={field.errorId} error={field.error} />}
		</div>
	);
}

/** The private key: pick the `.pem` file or paste it; once it is in the draft it is only counted, never shown again. */
function PrivateKeyField({
	field,
	dialog,
	handlers,
}: {
	field: ConnectionFieldViewModel;
	dialog: ConnectionDialogViewModel;
	handlers: ConnectionDialogHandlers;
}) {
	return (
		<Field field={field}>
			{(invalid) =>
				field.value === "" ? (
					<div className="flex flex-col gap-2">
						<div>
							<FilePickButton accept=".pem,.key,text/plain" onPick={handlers.onPickKey}>
								{translate("connections.dialog.pickFile")}
							</FilePickButton>
						</div>
						<Textarea
							id={field.inputId}
							rows={3}
							autoComplete="off"
							spellCheck={false}
							aria-describedby={field.describedBy}
							aria-invalid={invalid}
							placeholder={translate("connections.dialog.keyPaste")}
							className={fieldClass}
							value={field.value}
							onChange={(event) => handlers.onFieldChange(field.id, event.target.value)}
						/>
					</div>
				) : (
					<div className="flex flex-wrap items-center gap-2">
						<p
							id={field.inputId}
							className="rounded-control border border-line bg-surface-sunken px-2.5 py-1.5 text-sm"
						>
							{translate("connections.dialog.keyLoaded", { lines: dialog.privateKeyLines })}
						</p>
						<Button onClick={() => handlers.onFieldChange(field.id, "")}>
							{translate("connections.dialog.keyRemove")}
						</Button>
					</div>
				)
			}
		</Field>
	);
}

function SecretField({
	field,
	dialog,
	handlers,
}: {
	field: ConnectionFieldViewModel;
	dialog: ConnectionDialogViewModel;
	handlers: ConnectionDialogHandlers;
}) {
	const generated = dialog.kind === "github";
	return (
		<Field field={field}>
			{(invalid) => (
				<div className="flex gap-2">
					<Input
						type={field.inputType}
						id={field.inputId}
						name={field.id}
						autoComplete="off"
						spellCheck={false}
						aria-describedby={field.describedBy}
						aria-invalid={invalid}
						className="min-w-0 flex-1"
						value={field.value}
						onChange={(event) => handlers.onFieldChange(field.id, event.target.value)}
					/>
					{generated && (
						<>
							<Button onClick={handlers.onGenerate}>
								{translate("connections.dialog.generate")}
							</Button>
							<CopyButton
								value={field.value}
								label={translate("connections.dialog.copy")}
								copiedLabel={translate("connections.dialog.copied")}
								aria-label={translate("connections.dialog.copyLabel", { what: field.label })}
								disabled={field.value === ""}
								onCopy={handlers.onCopy}
							/>
						</>
					)}
				</div>
			)}
		</Field>
	);
}

function TextField({
	field,
	handlers,
}: {
	field: ConnectionFieldViewModel;
	handlers: ConnectionDialogHandlers;
}) {
	return (
		<Field field={field}>
			{(invalid) => (
				<Input
					type={field.inputType}
					id={field.inputId}
					name={field.id}
					inputMode={field.inputType === "text" ? numericMode : undefined}
					autoComplete="off"
					spellCheck={false}
					aria-describedby={field.describedBy}
					aria-invalid={invalid}
					value={field.value}
					onChange={(event) => handlers.onFieldChange(field.id, event.target.value)}
				/>
			)}
		</Field>
	);
}

function FieldOf({
	field,
	dialog,
	handlers,
}: {
	field: ConnectionFieldViewModel;
	dialog: ConnectionDialogViewModel;
	handlers: ConnectionDialogHandlers;
}) {
	if (field.id === "privateKey") {
		return <PrivateKeyField field={field} dialog={dialog} handlers={handlers} />;
	}
	if (field.id === "webhookSecret") {
		return <SecretField field={field} dialog={dialog} handlers={handlers} />;
	}
	return <TextField field={field} handlers={handlers} />;
}

function Checklist({ title, items }: { title: string; items: readonly string[] }) {
	return (
		<div className="flex flex-col gap-1">
			<h3 className="font-medium text-sm">{title}</h3>
			<ul className="flex flex-wrap gap-1.5">
				{items.map((item) => (
					<li key={item} className="rounded-control bg-surface-sunken px-2 py-0.5 text-xs">
						{item}
					</li>
				))}
			</ul>
		</div>
	);
}

/**
 * The Connect dialog of a service: the steps in the service, the values to paste into it (webhook URL and secret, the
 * permissions, the events), then the fields. The hub's problems show on the field they are about, with their hint; the
 * secrets typed here are the dialog's draft and go when it closes.
 */
export function ConnectionDialogView({
	dialog,
	connecting,
	handlers,
}: {
	dialog: ConnectionDialogViewModel | null;
	connecting: boolean;
	handlers: ConnectionDialogHandlers;
}) {
	const title = dialog ? dialog.title : "";
	const description = dialog ? dialog.description : "";
	return (
		<Dialog
			open={dialog !== null}
			onOpenChange={(open) => {
				if (!open) {
					handlers.onClose();
				}
			}}
			title={title}
			description={description}
			size="wide"
			footer={
				<>
					<Button onClick={handlers.onClose}>{translate("connections.dialog.cancel")}</Button>
					<Button
						variant="primary"
						type="submit"
						form="connection-form"
						disabled={!dialog?.canConnect || connecting}
					>
						{translate(connecting ? "connections.dialog.connecting" : "connections.dialog.connect")}
					</Button>
				</>
			}
		>
			{dialog && (
				<form
					id="connection-form"
					aria-label={dialog.title}
					className="-mx-1 flex max-h-[60dvh] min-h-0 flex-col"
					onSubmit={(event) => {
						event.preventDefault();
						handlers.onConnect();
					}}
				>
					<ScrollArea className="flex-1" viewportClassName="flex flex-col gap-4 px-1 py-1">
						<ol className="flex list-decimal flex-col gap-1 pl-5 text-ink-muted text-sm">
							{dialog.steps.map((step) => (
								<li key={step}>{step}</li>
							))}
						</ol>
						<div className="flex flex-col gap-1">
							<CopyField
								id="connection-webhook-url"
								fieldLabel={dialog.webhookUrl.label}
								value={dialog.webhookUrl.value}
								label={translate("connections.dialog.copy")}
								copiedLabel={translate("connections.dialog.copied")}
								copyAriaLabel={translate("connections.dialog.copyLabel", {
									what: dialog.webhookUrl.label,
								})}
								onCopy={handlers.onCopy}
							/>
							<p className="text-ink-muted text-xs">{dialog.webhookNote}</p>
						</div>
						{dialog.permissions.length > 0 && (
							<Checklist title={dialog.permissionsTitle} items={dialog.permissions} />
						)}
						<Checklist title={dialog.eventsTitle} items={dialog.events} />
						{dialog.fields.map((field) => (
							<FieldOf key={field.id} field={field} dialog={dialog} handlers={handlers} />
						))}
						{dialog.formError && <Problem id="connection-form-error" error={dialog.formError} />}
					</ScrollArea>
				</form>
			)}
		</Dialog>
	);
}
