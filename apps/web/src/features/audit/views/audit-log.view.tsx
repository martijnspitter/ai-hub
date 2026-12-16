import { translate } from "@/core/i18n/translate";
import { Badge } from "@/shared/ui/badge";
import { Button } from "@/shared/ui/button";
import { Select } from "@/shared/ui/select";
import { SettingsCard } from "@/shared/ui/settings-card";
import type { AuditEntryViewModel } from "../types/audit.types";
import { useAuditLog } from "../use-cases/use-audit-log.use-case";

function EntryView({ entry }: { entry: AuditEntryViewModel }) {
	return (
		<li
			data-testid="audit-entry"
			data-kind={entry.kind}
			className="flex flex-col gap-1.5 rounded-panel border border-line bg-surface p-3"
		>
			<div className="flex flex-wrap items-baseline gap-x-2 gap-y-1">
				<span className="font-medium">{entry.what}</span>
				{entry.what !== entry.kind && <Badge tone="neutral">{entry.kind}</Badge>}
				<time dateTime={entry.dateTime} className="ml-auto text-ink-muted text-xs">
					{entry.when}
				</time>
			</div>
			<p className="flex flex-wrap gap-x-2 text-sm">
				<span>{entry.who}</span>
				<span className="text-ink-muted">{entry.handle}</span>
				{entry.via && <span className="text-ink-muted">{entry.via}</span>}
			</p>
			<p className="break-all text-ink-muted text-xs">{entry.subject}</p>
			{entry.details.length > 0 && (
				<dl className="grid grid-cols-[max-content_1fr] gap-x-3 gap-y-0.5 text-xs">
					{entry.details.map((detail) => (
						<div key={detail.key} className="contents">
							<dt className="text-ink-muted">{detail.key}</dt>
							<dd className="break-all">{detail.value}</dd>
						</div>
					))}
				</dl>
			)}
		</li>
	);
}

/** The admin audit log: who did what and when, filterable by kind, a page at a time. Settings → Hub → Audit log. */
export function AuditLogView() {
	const { viewModel, handlers } = useAuditLog();
	return (
		<SettingsCard
			wide
			title={translate("audit.title")}
			data-testid="audit-log"
			actions={
				<div className="w-56 max-w-full">
					<Select
						aria-label={translate("audit.filter.label")}
						placeholder={translate("audit.filter.all")}
						options={viewModel.kinds}
						value={viewModel.kind}
						onValueChange={handlers.onKind}
					/>
				</div>
			}
		>
			{viewModel.status === "loading" && (
				<p className="text-ink-muted text-sm" role="status">
					{translate("audit.loading")}
				</p>
			)}
			{viewModel.status === "failed" && (
				<div className="flex items-center gap-3">
					<p className="text-danger text-sm">{translate("audit.failed")}</p>
					<Button onClick={handlers.onRetry}>{translate("common.retry")}</Button>
				</div>
			)}
			{viewModel.status === "ready" && viewModel.entries.length === 0 && (
				<p className="text-ink-muted text-sm">{translate("audit.empty")}</p>
			)}
			{viewModel.status === "ready" && viewModel.entries.length > 0 && (
				<ol aria-label={translate("audit.entries")} className="flex flex-col gap-2">
					{viewModel.entries.map((entry) => (
						<EntryView key={entry.id} entry={entry} />
					))}
				</ol>
			)}
			{viewModel.status === "ready" && viewModel.hasMore && (
				<div className="flex items-center gap-3">
					<Button onClick={handlers.onMore} disabled={viewModel.loadingMore}>
						{translate(viewModel.loadingMore ? "audit.loadingMore" : "audit.more")}
					</Button>
					{viewModel.moreFailed && (
						<p className="text-danger text-sm">{translate("audit.moreFailed")}</p>
					)}
				</div>
			)}
		</SettingsCard>
	);
}
