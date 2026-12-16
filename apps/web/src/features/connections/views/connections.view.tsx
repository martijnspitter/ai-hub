import { translate } from "@/core/i18n/translate";
import { Badge } from "@/shared/ui/badge";
import { Button } from "@/shared/ui/button";
import { Dialog } from "@/shared/ui/dialog";
import { SettingsCard } from "@/shared/ui/settings-card";
import { useConnections } from "../use-cases/use-connections.use-case";
import { ConnectionDialogView } from "./connection-dialog.view";

/**
 * Settings → Hub → Connections (#650): one card per service the org can connect (GitHub, Linear), for admins. A
 * connected card says who connected it, when and what it reads, and offers Revoke…; one that isn't says what the
 * connection would give and offers Connect…; revoked connections are folded under their card, newest first.
 */
export function ConnectionsView() {
	const { viewModel, handlers } = useConnections();
	return (
		<div className="contents" data-testid="connections">
			{viewModel.blocked && (
				<div
					role="alert"
					className="col-span-full flex flex-col gap-1 rounded-panel border border-warning bg-warning-soft p-4 text-sm"
				>
					<p className="font-medium">{viewModel.blocked.title}</p>
					<p>{viewModel.blocked.body}</p>
					{viewModel.blocked.hint && <p className="text-ink-muted">{viewModel.blocked.hint}</p>}
				</div>
			)}
			{viewModel.status === "loading" && (
				<p className="col-span-full text-ink-muted text-sm" role="status">
					{translate("connections.loading")}
				</p>
			)}
			{viewModel.status === "failed" && (
				<div className="col-span-full flex items-center gap-3">
					<p className="text-danger text-sm">{translate("connections.failed")}</p>
					<Button onClick={handlers.onRetry}>{translate("common.retry")}</Button>
				</div>
			)}
			{viewModel.status === "ready" && (
				<ul
					aria-label={translate("connections.list")}
					className="col-span-full flex flex-col gap-4"
				>
					{viewModel.cards.map((card) => (
						<li key={card.kind}>
							<SettingsCard
								wide
								title={card.title}
								actions={
									<Badge tone={card.state === "connected" ? "success" : "neutral"}>
										{translate(
											card.state === "connected"
												? "connections.badge.connected"
												: "connections.badge.none",
										)}
									</Badge>
								}
								data-testid="connection-card"
								data-kind={card.kind}
								data-state={card.state}
							>
								{card.state === "none" ? (
									<p className="text-ink-muted text-sm">{card.gives}</p>
								) : (
									<div className="flex flex-col gap-2 text-sm">
										<p className="text-ink-muted">{card.connectedBy}</p>
										{card.health && (
											<div
												data-testid="connection-health"
												data-state={card.health.state}
												className="flex flex-col items-start gap-1"
											>
												<Badge tone={card.health.tone}>{card.health.text}</Badge>
												{card.health.hint && (
													<p className="text-ink-muted text-xs">{card.health.hint}</p>
												)}
											</div>
										)}
										<dl className="grid grid-cols-[max-content_1fr] gap-x-4 gap-y-1">
											{card.facts.map((fact) => (
												<div key={fact.label} className="contents">
													<dt className="text-ink-muted">{fact.label}</dt>
													<dd className="min-w-0 break-words font-mono">{fact.value}</dd>
												</div>
											))}
										</dl>
										{card.note && <p className="text-ink-muted text-xs">{card.note}</p>}
									</div>
								)}
								<div>
									{card.revokeData ? (
										<Button
											aria-label={card.revokeLabel}
											onClick={() => handlers.onAskRevoke(card.revokeData ?? {})}
										>
											{translate("connections.revoke")}
										</Button>
									) : (
										<Button
											variant="primary"
											aria-label={card.connectLabel}
											disabled={!viewModel.canConnect}
											onClick={() => handlers.onCompose(card.composeData)}
										>
											{translate("connections.connect")}
										</Button>
									)}
								</div>
								{card.history.length > 0 && (
									<details className="text-sm">
										<summary className="cursor-pointer text-ink-muted hover:text-ink">
											{card.historyTitle}
										</summary>
										<ul className="mt-2 flex flex-col gap-2">
											{card.history.map((entry) => (
												<li
													key={entry.id}
													data-testid="connection-history"
													className="flex flex-col rounded-control bg-surface-sunken px-3 py-2"
												>
													<time dateTime={entry.revokedAt}>{entry.text}</time>
													<span className="text-ink-muted text-xs">{entry.connected}</span>
												</li>
											))}
										</ul>
									</details>
								)}
							</SettingsCard>
						</li>
					))}
				</ul>
			)}

			<ConnectionDialogView
				dialog={viewModel.dialog}
				connecting={viewModel.connecting}
				handlers={{
					onClose: handlers.onCloseDialog,
					onFieldChange: handlers.onFieldChange,
					onPickKey: handlers.onPickKey,
					onGenerate: handlers.onGenerate,
					onCopy: handlers.onCopy,
					onConnect: handlers.onConnect,
				}}
			/>
			<Dialog
				open={viewModel.revokeOpen}
				onOpenChange={(open) => {
					if (!open) {
						handlers.onCancelRevoke();
					}
				}}
				title={viewModel.revokeTitle}
				description={viewModel.revokeDescription}
				footer={
					<>
						<Button autoFocus onClick={handlers.onCancelRevoke}>
							{translate("connections.revokeDialog.cancel")}
						</Button>
						<Button variant="primary" onClick={handlers.onConfirmRevoke}>
							{translate("connections.revokeDialog.confirm")}
						</Button>
					</>
				}
			/>
		</div>
	);
}
