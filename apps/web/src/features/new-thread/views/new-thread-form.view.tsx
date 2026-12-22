import { markdownEditorLabels } from "@/core/i18n/markdown-editor-labels";
import { translate } from "@/core/i18n/translate";
import { ArgumentFieldsView } from "@/features/extensions";
import { cx } from "@/shared/lib/cx";
import { Avatar } from "@/shared/ui/avatar";
import { Button } from "@/shared/ui/button";
import { fieldClass } from "@/shared/ui/field-styles";
import { Icon } from "@/shared/ui/icon";
import { Input } from "@/shared/ui/input";
import { KeyCaps } from "@/shared/ui/key-caps";
import { MarkdownEditor } from "@/shared/ui/markdown-editor";
import { ScrollArea } from "@/shared/ui/scroll-area";
import { Select } from "@/shared/ui/select";
import { Switch } from "@/shared/ui/switch";
import { Tabs } from "@/shared/ui/tabs";
import type {
	CommandFormViewModel,
	NewThreadFormViewModel,
	NewThreadHandlers,
} from "../types/new-thread.types";

const startKeys = ["⌘↵"];

// On a phone every control is at least 44px tall and text fields are 16px (docs/design/04 §10a).
const tall = "min-h-11 text-base";
const focusRing = "border-focus! outline-2 outline-focus -outline-offset-1";

function FieldLabel({
	htmlFor,
	id,
	text,
	mark,
}: {
	/** The control this labels. A field that is not a form control (the Markdown editor) is named with `aria-labelledby` and `id` instead. */
	htmlFor?: string;
	id?: string;
	text: string;
	mark?: string | undefined;
}) {
	const words = (
		<>
			<span>{text}</span>
			{mark && <span className="font-normal text-ink-muted text-xs">{mark}</span>}
		</>
	);
	const className = "flex items-baseline gap-2 font-medium";
	return htmlFor ? (
		<label htmlFor={htmlFor} id={id} className={className}>
			{words}
		</label>
	) : (
		<span id={id} className={className}>
			{words}
		</span>
	);
}

/** A field's own words about what is wrong: under the field, read out with it. */
function FieldError({ id, children }: { id: string; children: string }) {
	return (
		<span id={id} role="alert" className="text-danger text-xs">
			{children}
		</span>
	);
}

/** The title: the first line of the thread; with a command it is optional, and the command line stands in. */
function TitleField({
	form,
	handlers,
	idPrefix,
	narrow,
}: {
	form: NewThreadFormViewModel;
	handlers: NewThreadHandlers;
	idPrefix: string;
	narrow: boolean;
}) {
	const id = `${idPrefix}-title`;
	const command = form.mode === "command";
	const errorId = `${id}-error`;
	const hintId = `${id}-hint`;
	return (
		<div className="flex flex-col gap-1 text-sm">
			<FieldLabel
				htmlFor={id}
				text={translate("newThread.field.title")}
				mark={translate(command ? "newThread.field.optional" : "newThread.field.required")}
			/>
			<Input
				id={id}
				autoComplete="off"
				maxLength={form.titleMax}
				value={form.title}
				placeholder={form.titlePlaceholder}
				aria-invalid={form.titleError !== ""}
				aria-describedby={form.titleError !== "" ? errorId : hintId}
				onChange={(event) => handlers.onTitleChange(event.target.value)}
				className={cx(narrow && tall, form.titleFocused && focusRing)}
			/>
			{form.titleError !== "" ? (
				<FieldError id={errorId}>{form.titleError}</FieldError>
			) : (
				<span id={hintId} className="text-ink-muted text-xs">
					{translate(command ? "newThread.command.titleNote" : "newThread.field.title.hint")}
				</span>
			)}
		</div>
	);
}

function MessagePanel({
	form,
	handlers,
	idPrefix,
}: {
	form: NewThreadFormViewModel;
	handlers: NewThreadHandlers;
	idPrefix: string;
}) {
	const id = `${idPrefix}-message`;
	const errorId = `${id}-error`;
	const hintId = `${id}-hint`;
	const labelId = `${id}-label`;
	return (
		<div className="flex flex-col gap-1 pt-3 text-sm">
			<FieldLabel
				id={labelId}
				text={translate("newThread.field.message")}
				mark={translate("newThread.field.optional")}
			/>
			{/* A form: `↵` is a line, `⌘↵` starts the thread (the same key as in every other field of the form). */}
			<MarkdownEditor
				value={form.message}
				onChange={handlers.onMessageChange}
				onSubmit={handlers.onSend}
				enter="newline"
				label={translate("newThread.field.message")}
				labels={markdownEditorLabels()}
				toolbar
				minLines={5}
				maxLength={form.messageMax}
				aria={{
					"aria-labelledby": labelId,
					"aria-invalid": form.messageError !== "",
					"aria-describedby": form.messageError !== "" ? errorId : hintId,
				}}
			/>
			{form.messageError !== "" ? (
				<FieldError id={errorId}>{form.messageError}</FieldError>
			) : (
				<span id={hintId} className="text-ink-muted text-xs">
					{translate("newThread.field.message.hint")}
				</span>
			)}
		</div>
	);
}

/** The argument form's fields (#668) under the command to run, then the first lines the thread will have. */
function CommandPanel({
	command,
	title,
	handlers,
	narrow,
}: {
	command: CommandFormViewModel;
	title: string;
	handlers: NewThreadHandlers;
	narrow: boolean;
}) {
	if (command.commands.length === 0) {
		return (
			<p
				role="status"
				className="mt-3 rounded-control bg-surface-sunken px-3 py-2 text-ink-muted text-sm"
			>
				{translate("newThread.command.none")}
			</p>
		);
	}
	return (
		<div className="flex flex-col gap-4 pt-3 text-sm">
			<div className="flex flex-col gap-1">
				<span className="font-medium">{translate("newThread.command.label")}</span>
				<Select
					aria-label={translate("newThread.command.label")}
					placeholder={translate("newThread.command.label")}
					options={command.commands}
					value={command.id}
					onValueChange={handlers.onCommandChange}
					className={cx(narrow && tall)}
				/>
			</div>
			<ArgumentFieldsView
				fields={command.fields}
				onChange={handlers.onArgumentChange}
				onPick={handlers.onArgumentChange}
				focusFirst={false}
			/>
			<div className="flex flex-col gap-1">
				<span className="text-ink-muted text-xs">{translate("newThread.command.root")}</span>
				<div
					data-testid="new-thread-root"
					className="flex flex-col gap-0.5 rounded-control border border-line bg-surface-sunken px-3 py-2 font-mono text-xs"
				>
					{title !== "" && <span className="truncate text-ink">{title}</span>}
					<span className="truncate text-accent-strong">{command.line}</span>
				</div>
				<span className="text-ink-muted text-xs">{translate("newThread.command.note")}</span>
			</div>
		</div>
	);
}

/** What the line under the repo says: whose repo it is, and what choosing another does. */
function repoHint(form: NewThreadFormViewModel, channel: string): string {
	if (form.repo === form.channelRepo) {
		return translate(
			form.channelRepo === ""
				? "newThread.field.repo.noChannelRepo"
				: "newThread.field.repo.channel",
			{ channel },
		);
	}
	return form.channelRepo === ""
		? translate("newThread.field.repo.otherNone", { channel })
		: translate("newThread.field.repo.other", { channel, repo: form.channelRepo });
}

/** Which repo the thread works in: the channel's unless chosen otherwise (#522); a click opens the repo picker. */
function RepoField({
	form,
	channel,
	handlers,
	idPrefix,
	narrow,
}: {
	form: NewThreadFormViewModel;
	channel: string;
	handlers: NewThreadHandlers;
	idPrefix: string;
	narrow: boolean;
}) {
	const id = `${idPrefix}-repo`;
	const channels = form.repo === form.channelRepo;
	const errorId = `${id}-error`;
	const hintId = `${id}-hint`;
	const described = form.repoError !== "" ? errorId : hintId;
	return (
		<div className="flex flex-col gap-1 text-sm">
			<span id={`${id}-label`} className="font-medium">
				{translate("newThread.field.repo")}
			</span>
			<button
				type="button"
				id={id}
				onClick={handlers.onChooseRepo}
				aria-labelledby={`${id}-label`}
				aria-describedby={described}
				title={translate("newThread.field.repo.choose", { repo: form.repo })}
				className={cx(fieldClass, "flex items-center gap-2 text-left", narrow && tall)}
			>
				<Icon name="repo" className="text-ink-muted" />
				<span className="min-w-0 flex-1 truncate">
					{form.repo === "" ? translate("newThread.field.repo.none") : form.repo}
				</span>
				{channels && form.repo !== "" && (
					<span className="shrink-0 text-ink-muted text-xs">
						{translate("newThread.field.repo.default")}
					</span>
				)}
				<Icon name="chevronDown" className="text-ink-muted" />
			</button>
			{form.repoError !== "" ? (
				<FieldError id={errorId}>{form.repoError}</FieldError>
			) : (
				<span id={hintId} className="flex flex-wrap items-center gap-x-2 text-ink-muted text-xs">
					{repoHint(form, channel)}
					{!channels && (
						<Button
							type="button"
							variant="ghost"
							onClick={handlers.onResetRepo}
							className={cx("px-1 py-0 text-xs", narrow && "min-h-11")}
						>
							{translate(
								form.channelRepo === ""
									? "newThread.field.repo.resetNone"
									: "newThread.field.repo.reset",
							)}
						</Button>
					)}
				</span>
			)}
		</div>
	);
}

/** "Ask my agent": a mention of your agent, so it takes the thread at once. */
function AskAgentField({
	form,
	handlers,
	narrow,
}: {
	form: NewThreadFormViewModel;
	handlers: NewThreadHandlers;
	narrow: boolean;
}) {
	return (
		<label
			data-unit="1"
			className={cx(
				"flex items-center gap-3 rounded-control border border-line px-3 py-2 text-sm",
				narrow && "min-h-11",
			)}
		>
			<Avatar shape="hexagon" />
			<span className="flex min-w-0 flex-1 flex-col">
				<span className="font-medium">{translate("newThread.agent.label")}</span>
				<span className="text-ink-muted text-xs">
					{translate("newThread.agent.hint", { agent: form.agentName })}
				</span>
			</span>
			<Switch checked={form.askAgent} onCheckedChange={handlers.onToggleAgent} />
		</label>
	);
}

/** The form's buttons: Cancel and Start thread, primary right-most; on a phone full width, primary first. */
function FooterView({
	form,
	handlers,
	narrow,
}: {
	form: NewThreadFormViewModel;
	handlers: NewThreadHandlers;
	narrow: boolean;
}) {
	return (
		<div className={cx("flex gap-2", narrow ? "flex-col-reverse" : "items-center justify-end")}>
			{!narrow && (
				<span className="mr-auto flex items-center gap-1.5 text-ink-muted text-xs">
					<KeyCaps keys={startKeys} />
					{translate("newThread.submit.hint")}
				</span>
			)}
			<Button onClick={handlers.onCancel} className={cx(narrow && tall)}>
				{translate("newThread.cancel")}
			</Button>
			<Button
				type="submit"
				variant="primary"
				disabled={form.sending}
				className={cx(narrow && tall)}
			>
				{form.sending
					? translate("newThread.sending")
					: translate(form.mode === "command" ? "newThread.submit.command" : "newThread.submit")}
			</Button>
		</div>
	);
}

/**
 * The New thread form (#769): Title (the first line of the thread), then a first message or a command, the repo, and "Ask
 * my agent" (a message only: a command goes to your agent anyway), and its buttons. On a phone the fields scroll and the
 * buttons stay pinned under them. The dialog around it (or the sheet) adds the heading.
 */
export function NewThreadFormView({
	form,
	channel,
	idPrefix,
	handlers,
	narrow = false,
	state,
}: {
	form: NewThreadFormViewModel;
	channel: string;
	/** Makes the ids of this copy of the form unique on the page. */
	idPrefix: string;
	handlers: NewThreadHandlers;
	narrow?: boolean;
	/** The workshop's name of the state the form is drawn in. */
	state?: string;
}) {
	return (
		<form
			aria-label={translate("newThread.form.label", { channel })}
			data-state={state}
			data-mode={form.mode}
			onSubmit={handlers.onSubmit}
			onKeyDown={handlers.onKeyDown}
			className={cx("flex min-h-0 flex-col", narrow ? "flex-1" : "gap-4")}
		>
			<ScrollArea
				surface={narrow ? "panel" : "surface"}
				className={cx(narrow ? "flex-1" : "max-h-[calc(100dvh-13rem)]")}
				viewportClassName={cx("flex flex-col gap-4 p-1", narrow && "px-4 pb-4")}
			>
				<TitleField form={form} handlers={handlers} idPrefix={idPrefix} narrow={narrow} />
				<Tabs
					aria-label={translate("newThread.mode.label")}
					value={form.mode}
					onValueChange={handlers.onModeChange}
					tabs={[
						{
							value: "message",
							label: translate("newThread.mode.message"),
							content: <MessagePanel form={form} handlers={handlers} idPrefix={idPrefix} />,
						},
						{
							value: "command",
							label: translate("newThread.mode.command"),
							content: form.command && (
								<CommandPanel
									command={form.command}
									title={form.title}
									handlers={handlers}
									narrow={narrow}
								/>
							),
						},
					]}
				/>
				<RepoField
					form={form}
					channel={channel}
					handlers={handlers}
					idPrefix={idPrefix}
					narrow={narrow}
				/>
				{form.mode === "message" && (
					<AskAgentField form={form} handlers={handlers} narrow={narrow} />
				)}
				{form.refusal !== "" && (
					<p role="alert" className="text-danger text-sm">
						{form.refusal}
					</p>
				)}
			</ScrollArea>
			<div
				className={cx(
					narrow && "border-line border-t px-4 pt-3 pb-[max(1rem,env(safe-area-inset-bottom))]",
				)}
			>
				<FooterView form={form} handlers={handlers} narrow={narrow} />
			</div>
		</form>
	);
}
