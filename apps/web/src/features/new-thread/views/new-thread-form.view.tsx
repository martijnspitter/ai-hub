import { translate } from "@/core/i18n/translate";
import { cx } from "@/shared/lib/cx";
import { Avatar } from "@/shared/ui/avatar";
import { Button } from "@/shared/ui/button";
import { fieldClass } from "@/shared/ui/field-styles";
import { Icon } from "@/shared/ui/icon";
import { Input } from "@/shared/ui/input";
import { KeyCaps } from "@/shared/ui/key-caps";
import { ReferenceTag } from "@/shared/ui/reference-tag";
import { Select } from "@/shared/ui/select";
import { Switch } from "@/shared/ui/switch";
import { Tabs } from "@/shared/ui/tabs";
import { Textarea } from "@/shared/ui/textarea";
import type { CommandFormViewModel, NewThreadFormViewModel } from "../types/new-thread.types";

const noop = () => undefined;
const startKeys = ["⌘↵"];

// On a phone every control is at least 44px tall and text fields are 16px (docs/design/04 §10a).
const tall = "min-h-11 text-base";
const pickClass =
	"flex w-full flex-col items-start gap-0.5 rounded-control border border-line px-3 py-2 text-left hover:bg-hover focus-visible:outline-2 focus-visible:outline-focus aria-pressed:border-accent-strong aria-pressed:bg-selected max-md:min-h-11";
const focusRing = "border-focus! outline-2 outline-focus -outline-offset-1";

function FieldLabel({
	htmlFor,
	text,
	mark,
}: {
	htmlFor: string;
	text: string;
	mark?: string | undefined;
}) {
	return (
		<label htmlFor={htmlFor} className="flex items-baseline gap-2 font-medium">
			<span>{text}</span>
			{mark && <span className="font-normal text-ink-muted text-xs">{mark}</span>}
		</label>
	);
}

/** The title: the first line of the thread; with a command it is optional, and the command line stands in. */
function TitleField({
	form,
	idPrefix,
	narrow,
}: {
	form: NewThreadFormViewModel;
	idPrefix: string;
	narrow: boolean;
}) {
	const id = `${idPrefix}-title`;
	const command = form.mode === "command";
	const errorId = `${id}-error`;
	const hintId = `${id}-hint`;
	const described = form.titleError !== "" ? errorId : hintId;
	return (
		<div className="flex flex-col gap-1 text-sm">
			<FieldLabel
				htmlFor={id}
				text={translate("newThread.field.title")}
				mark={translate(command ? "newThread.field.optional" : "newThread.field.required")}
			/>
			<Input
				id={id}
				readOnly
				autoComplete="off"
				value={form.title}
				placeholder={form.titlePlaceholder}
				aria-invalid={form.titleError !== ""}
				aria-describedby={described}
				className={cx(narrow && tall, form.titleFocused && focusRing)}
			/>
			{form.titleError !== "" ? (
				<span id={errorId} role="alert" className="text-danger text-xs">
					{form.titleError}
				</span>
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
	idPrefix,
	narrow,
}: {
	form: NewThreadFormViewModel;
	idPrefix: string;
	narrow: boolean;
}) {
	const id = `${idPrefix}-message`;
	return (
		<div className="flex flex-col gap-1 text-sm">
			<FieldLabel
				htmlFor={id}
				text={translate("newThread.field.message")}
				mark={translate("newThread.field.optional")}
			/>
			<Textarea
				id={id}
				readOnly
				rows={5}
				value={form.message}
				aria-describedby={`${id}-hint`}
				className={cx(fieldClass, "resize-none", narrow && "text-base")}
			/>
			<span id={`${id}-hint`} className="text-ink-muted text-xs">
				{translate("newThread.field.message.hint")}
			</span>
		</div>
	);
}

/** The argument form's look (#668, #732): the pull requests offered with their state and CI, a typed value, a choice. */
function CommandPanel({
	command,
	title,
	idPrefix,
	narrow,
}: {
	command: CommandFormViewModel;
	title: string;
	idPrefix: string;
	narrow: boolean;
}) {
	const id = `${idPrefix}-reference`;
	return (
		<div className="flex flex-col gap-4 text-sm">
			<div className="flex flex-col gap-1">
				<span className="font-medium">{translate("newThread.command.label")}</span>
				<Select
					aria-label={translate("newThread.command.label")}
					placeholder={translate("newThread.command.label")}
					options={command.commands}
					value={command.id}
					onValueChange={noop}
					className={cx(narrow && tall)}
				/>
			</div>
			<div className="flex flex-col gap-1">
				<FieldLabel
					htmlFor={id}
					text={translate("newThread.command.reference")}
					mark={translate("newThread.field.required")}
				/>
				<ul
					aria-label={translate("newThread.command.reference.list")}
					className="flex flex-col gap-1"
				>
					{command.picks.map((pick) => (
						<li key={pick.key}>
							<button
								type="button"
								aria-pressed={pick.selected}
								onClick={noop}
								className={cx(pickClass, narrow && "min-h-11")}
							>
								<span className="flex flex-wrap items-center gap-x-2 gap-y-1">
									<ReferenceTag tag={pick.tag} />
								</span>
								<span className="text-ink-muted text-xs">{pick.title}</span>
							</button>
						</li>
					))}
				</ul>
				<Input
					id={id}
					readOnly
					autoComplete="off"
					value={command.reference}
					aria-describedby={`${id}-hint`}
					className={cx(narrow && tall)}
				/>
				<span id={`${id}-hint`} className="text-ink-muted text-xs">
					{translate("newThread.command.reference.hint")}
				</span>
			</div>
			<div className="flex flex-col gap-1">
				<span className="font-medium">{translate("newThread.command.focus")}</span>
				<Select
					aria-label={translate("newThread.command.focus")}
					placeholder={translate("newThread.command.focus")}
					options={command.focusOptions}
					value={command.focus}
					onValueChange={noop}
					className={cx(narrow && tall)}
				/>
			</div>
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

/** Which repo the thread works in: the channel's unless chosen otherwise (#522); a click opens the repo picker. */
function RepoField({
	form,
	channel,
	idPrefix,
	narrow,
}: {
	form: NewThreadFormViewModel;
	channel: string;
	idPrefix: string;
	narrow: boolean;
}) {
	const id = `${idPrefix}-repo`;
	const channels = form.repo === form.channelRepo;
	return (
		<div className="flex flex-col gap-1 text-sm">
			<span id={`${id}-label`} className="font-medium">
				{translate("newThread.field.repo")}
			</span>
			<button
				type="button"
				id={id}
				onClick={noop}
				aria-labelledby={`${id}-label`}
				aria-describedby={`${id}-hint`}
				title={translate("newThread.field.repo.choose", { repo: form.repo })}
				className={cx(fieldClass, "flex items-center gap-2 text-left", narrow && tall)}
			>
				<Icon name="repo" className="text-ink-muted" />
				<span className="min-w-0 flex-1 truncate">{form.repo}</span>
				{channels && (
					<span className="shrink-0 text-ink-muted text-xs">
						{translate("newThread.field.repo.default")}
					</span>
				)}
				<Icon name="chevronDown" className="text-ink-muted" />
			</button>
			<span
				id={`${id}-hint`}
				className="flex flex-wrap items-center gap-x-2 text-ink-muted text-xs"
			>
				{channels
					? translate("newThread.field.repo.channel", { channel })
					: translate("newThread.field.repo.other", { channel, repo: form.channelRepo })}
				{!channels && (
					<Button
						type="button"
						variant="ghost"
						className={cx("px-1 py-0 text-xs", narrow && "min-h-11")}
					>
						{translate("newThread.field.repo.reset")}
					</Button>
				)}
			</span>
		</div>
	);
}

/** "Ask my agent": a mention of your agent, so it takes the thread at once. */
function AskAgentField({ form, narrow }: { form: NewThreadFormViewModel; narrow: boolean }) {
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
			<Switch checked={form.askAgent} onCheckedChange={noop} />
		</label>
	);
}

/**
 * The fields of the New thread form (#769): Title (the first line of the thread), then a first message or a command, the
 * repo, and "Ask my agent" (a message only: a command goes to your agent anyway). The place around it adds the buttons.
 */
export function NewThreadFormView({
	form,
	channel,
	idPrefix,
	narrow = false,
}: {
	form: NewThreadFormViewModel;
	channel: string;
	/** Makes the ids of this copy of the form unique on the page. */
	idPrefix: string;
	narrow?: boolean;
}) {
	return (
		<form
			aria-label={translate("newThread.form.label", { channel })}
			data-state={form.key}
			data-mode={form.mode}
			onSubmit={(event) => event.preventDefault()}
			className="flex flex-col gap-4"
		>
			<TitleField form={form} idPrefix={idPrefix} narrow={narrow} />
			<Tabs
				aria-label={translate("newThread.mode.label")}
				value={form.mode}
				onValueChange={noop}
				tabs={[
					{
						value: "message",
						label: translate("newThread.mode.message"),
						content: <MessagePanel form={form} idPrefix={idPrefix} narrow={narrow} />,
					},
					{
						value: "command",
						label: translate("newThread.mode.command"),
						content: form.command && (
							<CommandPanel
								command={form.command}
								title={form.title}
								idPrefix={idPrefix}
								narrow={narrow}
							/>
						),
					},
				]}
			/>
			<RepoField form={form} channel={channel} idPrefix={idPrefix} narrow={narrow} />
			{form.mode === "message" && <AskAgentField form={form} narrow={narrow} />}
		</form>
	);
}

/** The form's buttons: Cancel and Start thread, primary right-most; on a phone full width, primary first. */
export function NewThreadFooterView({
	form,
	narrow = false,
	showKey = !narrow,
}: {
	form: NewThreadFormViewModel;
	narrow?: boolean;
	/** The key hint ("⌘↵ to start"): where a keyboard is and there is room (not on a phone, not in the panel). */
	showKey?: boolean;
}) {
	return (
		<div className={cx("flex gap-2", narrow ? "flex-col-reverse" : "items-center justify-end")}>
			{showKey && (
				<span className="mr-auto flex items-center gap-1.5 text-ink-muted text-xs">
					<KeyCaps keys={startKeys} />
					{translate("newThread.submit.hint")}
				</span>
			)}
			<Button className={cx(narrow && tall)}>{translate("newThread.cancel")}</Button>
			<Button variant="primary" className={cx(narrow && tall)}>
				{translate(form.mode === "command" ? "newThread.submit.command" : "newThread.submit")}
			</Button>
		</div>
	);
}
