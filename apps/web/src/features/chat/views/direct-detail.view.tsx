import type { CommandViewItem } from "@/core/actions/command-view";
import { translate } from "@/core/i18n/translate";
import { useDirectDetail } from "../use-cases/use-direct-detail.use-case";

/** The "New conversation" view's detail pane: the last messages of the conversation you have, or that you have none. */
export function DirectDetailView({ item }: { item: CommandViewItem }) {
	const { viewModel } = useDirectDetail(item.detail);
	return (
		<section aria-label={translate("chat.direct.detail.label")} className="flex flex-col gap-3 p-4">
			<h2 className="font-semibold text-sm">{item.label}</h2>
			{viewModel.none && (
				<p className="text-ink-muted text-sm">{translate("chat.direct.detail.none")}</p>
			)}
			{viewModel.loading && (
				<p className="text-ink-muted text-sm">{translate("chat.direct.detail.loading")}</p>
			)}
			{viewModel.failed && (
				<p className="text-danger text-sm">{translate("chat.direct.detail.failed")}</p>
			)}
			{viewModel.messages.map((message) => (
				<div key={message.id} className="flex flex-col gap-0.5 text-ink-muted">
					<p className="font-medium text-xs">{message.author}</p>
					<p className="line-clamp-3 text-sm">{message.text}</p>
				</div>
			))}
		</section>
	);
}
