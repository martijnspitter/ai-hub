import { translate } from "@/core/i18n/translate";
import { Toast, ToastRegion } from "@/shared/ui/toast";
import { useNotices } from "../use-cases/use-notices.use-case";

export function NoticesView() {
	const { viewModel, handlers } = useNotices();
	return (
		<ToastRegion label={translate("notices.label")}>
			{viewModel.items.map((notice) => (
				<li key={notice.id}>
					<Toast
						tone="danger"
						title={notice.message}
						hint={notice.hint}
						dismissLabel={translate("notices.dismiss")}
						onDismiss={() => handlers.onDismiss(notice.id)}
					/>
				</li>
			))}
		</ToastRegion>
	);
}
