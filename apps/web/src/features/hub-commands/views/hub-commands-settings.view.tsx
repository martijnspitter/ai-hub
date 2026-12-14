import { markdownLabels } from "@/core/i18n/markdown-labels";
import { translate } from "@/core/i18n/translate";
import { Badge } from "@/shared/ui/badge";
import { Button } from "@/shared/ui/button";
import { Dialog } from "@/shared/ui/dialog";
import { Markdown } from "@/shared/ui/markdown";
import { Switch } from "@/shared/ui/switch";
import type { HubCommandRowViewModel, HubExtensionViewModel } from "../types/hub-commands.types";
import { useHubCommandsSettings } from "../use-cases/use-hub-commands-settings.use-case";

type Settings = ReturnType<typeof useHubCommandsSettings>;

function CommandRow({
	command,
	isAdmin,
	switching,
	onSwitch,
}: {
	command: HubCommandRowViewModel;
	isAdmin: boolean;
	switching: boolean;
	onSwitch: Settings["handlers"]["onSwitch"];
}) {
	return (
		<li
			data-testid="hub-command"
			data-command={command.key}
			data-enabled={command.enabled}
			className="flex items-start gap-4 rounded-panel border border-line bg-surface p-3"
		>
			<div className="flex min-w-0 flex-1 flex-col gap-1">
				<p className="flex flex-wrap items-baseline gap-x-2">
					<span className="font-medium">{command.title}</span>
					<code className="text-ink-muted text-xs">{command.slash}</code>
				</p>
				{command.description !== "" && (
					<p className="text-ink-muted text-sm">{command.description}</p>
				)}
				{command.prompt !== "" && (
					<details className="text-sm">
						<summary className="cursor-pointer rounded-control text-ink-muted hover:text-ink focus-visible:outline-2 focus-visible:outline-focus max-md:min-h-11">
							{translate("hubCommands.showPrompt")}
						</summary>
						<div className="mt-2 rounded-control border border-line bg-surface-sunken px-3 py-2">
							<Markdown body={command.prompt} labels={markdownLabels()} />
						</div>
					</details>
				)}
			</div>
			{isAdmin && (
				<span className="flex shrink-0 items-center gap-2 max-md:min-h-11">
					<span aria-hidden="true" className="text-ink-muted text-xs">
						{command.state}
					</span>
					<Switch
						checked={command.enabled}
						disabled={switching}
						aria-label={command.switchLabel}
						onCheckedChange={(on) => onSwitch(command.extensionId, command.commandId, on)}
					/>
				</span>
			)}
		</li>
	);
}

function ExtensionSection({
	extension,
	viewModel,
	handlers,
}: {
	extension: HubExtensionViewModel;
	viewModel: Settings["viewModel"];
	handlers: Settings["handlers"];
}) {
	const headingId = `hub-extension-${extension.id}`;
	return (
		<section
			aria-labelledby={headingId}
			data-testid="hub-extension"
			data-extension={extension.id}
			className="flex flex-col gap-2"
		>
			<header className="flex flex-wrap items-start gap-x-4 gap-y-2">
				<div className="flex min-w-0 flex-1 flex-col gap-0.5">
					<h2 id={headingId} className="flex flex-wrap items-center gap-2 font-semibold text-lg">
						<span>{extension.name}</span>
						{extension.badge !== "" && <Badge tone="accent">{extension.badge}</Badge>}
						{extension.version !== "" && (
							<span className="font-normal text-ink-muted text-sm">{extension.version}</span>
						)}
					</h2>
					{extension.offered !== "" && extension.offeredAt && (
						<time dateTime={extension.offeredAt} className="text-ink-muted text-xs">
							{extension.offered}
						</time>
					)}
				</div>
				{viewModel.isAdmin && extension.canWithdraw && (
					<Button
						aria-label={extension.withdrawLabel}
						onClick={() => handlers.onAskWithdraw(extension.id, extension.name)}
					>
						{translate("hubCommands.withdraw")}
					</Button>
				)}
			</header>
			<ul aria-labelledby={headingId} className="flex flex-col gap-2">
				{extension.commands.map((command) => (
					<CommandRow
						key={command.key}
						command={command}
						isAdmin={viewModel.isAdmin}
						switching={viewModel.switching}
						onSwitch={handlers.onSwitch}
					/>
				))}
			</ul>
		</section>
	);
}

/**
 * Settings → Hub → Commands (#738): the hub's own commands by extension, the default set first, each with what it does
 * and its prompt (folded). Admins get a switch per command (on for everyone, or off) and Withdraw for an offered extension
 * (which confirms first); members see the commands they have, read-only. Offering is the CLI's: the page says how.
 */
export function HubCommandsSettingsView() {
	const { viewModel, handlers } = useHubCommandsSettings();
	return (
		<div className="flex flex-col gap-8" data-testid="hub-commands">
			<p className="text-ink-muted text-sm">
				{translate(viewModel.isAdmin ? "hubCommands.offerHint" : "hubCommands.memberHint")}
			</p>
			{viewModel.status === "loading" && (
				<p className="text-ink-muted text-sm" role="status">
					{translate("hubCommands.loading")}
				</p>
			)}
			{viewModel.status === "failed" && (
				<div className="flex items-center gap-3">
					<p className="text-danger text-sm">{translate("hubCommands.failed")}</p>
					<Button onClick={handlers.onRetry}>{translate("common.retry")}</Button>
				</div>
			)}
			{viewModel.empty && (
				<p className="rounded-panel border border-line border-dashed p-4 text-ink-muted text-sm">
					{translate("hubCommands.emptyMember")}
				</p>
			)}
			{viewModel.status === "ready" &&
				viewModel.extensions.map((extension) => (
					<ExtensionSection
						key={extension.id}
						extension={extension}
						viewModel={viewModel}
						handlers={handlers}
					/>
				))}
			{viewModel.noOffers && (
				<p className="rounded-panel border border-line border-dashed p-4 text-ink-muted text-sm">
					{translate("hubCommands.noOffers")}
				</p>
			)}
			<Dialog
				open={viewModel.withdrawalOpen}
				onOpenChange={(open) => {
					if (!open) {
						handlers.onCancelWithdraw();
					}
				}}
				title={viewModel.withdrawalTitle}
				description={viewModel.withdrawalDescription}
				footer={
					<>
						<Button autoFocus onClick={handlers.onCancelWithdraw}>
							{translate("hubCommands.withdrawCancel")}
						</Button>
						<Button variant="primary" onClick={handlers.onConfirmWithdraw}>
							{translate("hubCommands.withdrawConfirm")}
						</Button>
					</>
				}
			/>
		</div>
	);
}
