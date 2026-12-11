import { translate } from "@/core/i18n/translate";
import { paths } from "@/shared/lib/paths";
import { Avatar } from "@/shared/ui/avatar";
import { Badge } from "@/shared/ui/badge";
import { Button } from "@/shared/ui/button";
import { CommandLink } from "@/shared/ui/command-link";
import { Dialog } from "@/shared/ui/dialog";
import { Icon } from "@/shared/ui/icon";
import { Menu } from "@/shared/ui/menu";
import { Selectable } from "@/shared/ui/selectable";
import { useMembers } from "../use-cases/use-members.use-case";

type Members = ReturnType<typeof useMembers>;

function RowView({
	row,
	selected,
	narrow,
	handlers,
}: {
	row: Members["viewModel"]["active"][number];
	selected: boolean;
	narrow: boolean;
	handlers: Members["handlers"];
}) {
	return (
		<Selectable
			selected={selected}
			onSelect={() => handlers.onSelect(row.id)}
			data-testid="member-row"
			data-user={row.id}
			data-unit={row.unit}
			className="flex items-center gap-3 rounded-panel border border-line bg-surface p-3 data-[selected=true]:bg-selected max-md:items-start"
		>
			<Avatar shape="round" initials={row.initials} className="mt-0.5 size-8 text-xs" />
			<div className="flex min-w-0 flex-1 flex-col gap-0.5">
				<p className="flex flex-wrap items-center gap-x-2 gap-y-1">
					<span className="font-medium">{row.name}</span>
					<span className="text-ink-muted text-sm">{row.handle}</span>
					{row.isAdmin && <Badge tone="accent">{translate("members.badge.admin")}</Badge>}
					{row.isYou && <Badge>{translate("members.badge.you")}</Badge>}
				</p>
				<p className="flex flex-wrap gap-x-3 text-ink-muted text-xs">
					<span className="break-all">{row.email}</span>
					{row.deactivated && row.deactivatedAt && (
						<time dateTime={row.deactivatedAt}>{row.deactivated}</time>
					)}
				</p>
			</div>
			<Menu
				aria-label={row.menuLabel}
				sheet={
					narrow ? { title: row.menuLabel, closeLabel: translate("members.menu.close") } : undefined
				}
				trigger={
					<button
						type="button"
						aria-label={row.menuLabel}
						className="inline-flex size-8 shrink-0 items-center justify-center rounded-control text-ink-muted hover:bg-hover hover:text-ink focus-visible:outline-2 focus-visible:outline-focus max-md:size-11"
					>
						<Icon name="more" />
					</button>
				}
				items={row.menu.map((item) => ({
					id: item.id,
					label: item.label,
					tone: item.tone,
					disabled: item.disabled,
					onSelect: () => handlers.onMenuAction(item.actionId, row.data),
				}))}
			/>
		</Selectable>
	);
}

/**
 * Settings → Hub → Members (#649): everyone in the org, admins first, then the deactivated in their own section; each
 * row's menu promotes, demotes, deactivates (after a question, Cancel focused) or reactivates. For admins only.
 */
export function MembersView() {
	const { viewModel, handlers } = useMembers();
	return (
		<div className="flex flex-col gap-6" data-testid="members">
			{viewModel.status === "loading" && (
				<p className="text-ink-muted text-sm" role="status">
					{translate("members.loading")}
				</p>
			)}
			{viewModel.status === "failed" && (
				<div className="flex items-center gap-3">
					<p className="text-danger text-sm">{translate("members.failed")}</p>
					<Button onClick={handlers.onRetry}>{translate("common.retry")}</Button>
				</div>
			)}
			{viewModel.status === "ready" && (
				<>
					<ul aria-label={translate("members.list")} className="flex flex-col gap-2">
						{viewModel.active.map((row) => (
							<RowView
								key={row.id}
								row={row}
								selected={row.id === viewModel.selectedId}
								narrow={viewModel.narrow}
								handlers={handlers}
							/>
						))}
					</ul>
					{viewModel.alone && (
						<div className="flex flex-col gap-1 rounded-panel border border-line border-dashed p-4 text-sm">
							<p className="font-medium">{translate("members.alone.title")}</p>
							<p className="text-ink-muted">{translate("members.alone.body")}</p>
							<CommandLink href={paths.getStarted} className="text-accent-strong hover:underline">
								{translate("members.alone.link")}
							</CommandLink>
						</div>
					)}
					{viewModel.deactivated.length > 0 && (
						<section aria-labelledby="members-deactivated" className="flex flex-col gap-2">
							<div className="flex flex-col gap-1">
								<h2 id="members-deactivated" className="font-semibold text-lg">
									{translate("members.deactivatedSection")}
								</h2>
								<p className="text-ink-muted text-sm">{translate("members.deactivatedHint")}</p>
							</div>
							<ul aria-labelledby="members-deactivated" className="flex flex-col gap-2">
								{viewModel.deactivated.map((row) => (
									<RowView
										key={row.id}
										row={row}
										selected={row.id === viewModel.selectedId}
										narrow={viewModel.narrow}
										handlers={handlers}
									/>
								))}
							</ul>
						</section>
					)}
				</>
			)}
			<Dialog
				open={viewModel.confirmationOpen}
				onOpenChange={(open) => {
					if (!open) {
						handlers.onCancelConfirmation();
					}
				}}
				title={viewModel.confirmationTitle}
				description={viewModel.confirmationDescription}
				footer={
					<>
						<Button autoFocus onClick={handlers.onCancelConfirmation}>
							{translate("members.cancel")}
						</Button>
						<Button variant="primary" onClick={handlers.onConfirm}>
							{viewModel.confirmationConfirm}
						</Button>
					</>
				}
			/>
		</div>
	);
}
