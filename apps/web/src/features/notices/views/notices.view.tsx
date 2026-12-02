import { translate } from "@/core/i18n/translate";
import { Button } from "@/shared/ui/button";
import { useNotices } from "../use-cases/use-notices.use-case";

export function NoticesView() {
	const { viewModel, handlers } = useNotices();
	return (
		<ul
			aria-label={translate("notices.label")}
			className="pointer-events-none fixed right-4 bottom-4 flex w-80 flex-col gap-2"
		>
			{viewModel.items.map((notice) => (
				<li
					key={notice.id}
					role="alert"
					className="pointer-events-auto flex items-start gap-3 rounded-panel border border-danger/30 bg-danger-soft p-3 text-sm shadow-panel"
				>
					<div className="flex flex-1 flex-col gap-1">
						<span className="font-medium text-danger">{notice.message}</span>
						{notice.hint && <span className="text-ink-muted">{notice.hint}</span>}
					</div>
					<Button
						variant="ghost"
						className="px-2 py-0.5 text-xs"
						onClick={() => handlers.onDismiss(notice.id)}
					>
						{translate("notices.dismiss")}
					</Button>
				</li>
			))}
		</ul>
	);
}
