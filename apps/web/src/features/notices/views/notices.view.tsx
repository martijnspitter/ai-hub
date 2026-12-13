import type { ReactNode } from "react";
import { translate } from "@/core/i18n/translate";
import { Toast, ToastRegion } from "@/shared/ui/toast";
import { useNotices } from "../use-cases/use-notices.use-case";

/** The toast stack. `leading` is more toasts (each an `li`) the shell puts first, such as the new-version toast. */
export function NoticesView({ leading }: { leading?: ReactNode }) {
	const { viewModel, handlers } = useNotices();
	return (
		<ToastRegion label={translate("notices.label")}>
			{leading}
			{viewModel.items.map((notice) => (
				<li key={notice.id}>
					<Toast
						tone={notice.tone}
						title={notice.message}
						hint={notice.hint}
						{...(notice.action
							? {
									action: {
										label: notice.action.label,
										onAction: () => handlers.onAction(notice.id),
									},
								}
							: {})}
						dismissLabel={translate("notices.dismiss")}
						onDismiss={() => handlers.onDismiss(notice.id)}
					/>
				</li>
			))}
		</ToastRegion>
	);
}
