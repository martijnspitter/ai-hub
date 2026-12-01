import { Link, Outlet } from "@tanstack/react-router";
import { translate } from "@/core/i18n/translate";
import { NoticesView } from "@/features/notices";
import { ServerInfoView } from "@/features/server-info";
import { AccountView } from "@/features/session";
import { Badge } from "@/shared/ui/badge";
import { useAppShell } from "./use-app-shell.use-case";

export function AppShellView() {
	const { viewModel } = useAppShell();
	return (
		<div className="grid min-h-dvh grid-cols-[15rem_1fr]">
			<aside className="flex flex-col gap-6 border-line border-r bg-surface p-4">
				<header className="flex items-center justify-between gap-2">
					<span className="font-semibold text-lg">{translate("app.name")}</span>
					<Badge
						role="status"
						tone={viewModel.connection.tone}
						aria-label={translate("connection.label")}
					>
						{viewModel.connection.label}
					</Badge>
				</header>
				<nav aria-label={translate("nav.label")}>
					<ul className="flex flex-col gap-0.5">
						{viewModel.levels.map((level) => (
							<li key={level.to}>
								<Link
									to={level.to}
									className="flex items-center justify-between rounded-control px-3 py-1.5 text-ink-muted text-sm hover:bg-surface-sunken hover:text-ink"
									activeProps={{ className: "bg-accent-soft font-medium text-ink" }}
								>
									{level.label}
									{level.later && <Badge>{translate("nav.later")}</Badge>}
								</Link>
							</li>
						))}
					</ul>
				</nav>
				<div className="mt-auto flex flex-col gap-4">
					<AccountView />
					<ServerInfoView />
				</div>
			</aside>
			<main className="overflow-auto p-8">
				<Outlet />
			</main>
			<NoticesView />
		</div>
	);
}
