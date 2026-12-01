import { Link } from "@tanstack/react-router";
import { translate } from "@/core/i18n/translate";
import { Card } from "@/shared/ui/card";
import { useChannelList } from "../use-cases/use-channel-list.use-case";

export function ChannelListView() {
	const { viewModel } = useChannelList();
	return (
		<div className="flex flex-col gap-4">
			<h1 className="font-semibold text-2xl">{translate("channels.title")}</h1>
			{viewModel.isEmpty ? (
				<p className="text-ink-muted">{translate("channels.empty")}</p>
			) : (
				<ul aria-label={translate("channels.title")} className="flex flex-col gap-2">
					{viewModel.items.map((item) => (
						<li key={item.id}>
							<Link to="/channels/$channel" params={{ channel: item.name }} className="block">
								<Card className="flex flex-col gap-1 hover:bg-surface-sunken">
									<span className="font-medium">{item.label}</span>
									{item.topic && <span className="text-ink-muted text-sm">{item.topic}</span>}
								</Card>
							</Link>
						</li>
					))}
				</ul>
			)}
		</div>
	);
}
