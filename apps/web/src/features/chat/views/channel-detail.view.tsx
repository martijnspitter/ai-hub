import type { CommandViewItem } from "@/core/actions/command-view";
import { translate } from "@/core/i18n/translate";
import { useChannelDetail } from "../use-cases/use-channel-detail.use-case";

/** The channels view's detail pane: the topic and the latest threads, or what creating a channel does. */
export function ChannelDetailView({ item }: { item: CommandViewItem }) {
	const { viewModel } = useChannelDetail(item.detail);
	return (
		<section aria-label={translate("channels.detail.label")} className="flex flex-col gap-3 p-4">
			<h2 className="font-semibold text-sm">{item.label}</h2>
			{viewModel.create ? (
				<p className="text-ink-muted text-sm">{translate("channels.detail.create")}</p>
			) : (
				<>
					<p className="text-ink-muted text-sm">
						{viewModel.topic === "" ? translate("channels.detail.noTopic") : viewModel.topic}
					</p>
					<h3 className="font-medium text-ink-muted text-xs">
						{translate("channels.detail.threads")}
					</h3>
					{viewModel.loading && (
						<p className="text-ink-muted text-sm">{translate("channels.detail.loading")}</p>
					)}
					{viewModel.failed && (
						<p className="text-danger text-sm">{translate("channels.detail.failed")}</p>
					)}
					{!viewModel.loading && !viewModel.failed && viewModel.messages.length === 0 && (
						<p className="text-ink-muted text-sm">{translate("channels.detail.noThreads")}</p>
					)}
					{viewModel.messages.map((message) => (
						<div key={message.id} className="flex flex-col gap-0.5 text-ink-muted">
							<p className="font-medium text-xs">{message.author}</p>
							<p className="line-clamp-3 text-sm">{message.text}</p>
						</div>
					))}
				</>
			)}
		</section>
	);
}
