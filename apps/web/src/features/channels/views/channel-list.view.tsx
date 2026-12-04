import { translate } from "@/core/i18n/translate";
import { paths } from "@/shared/lib/paths";
import { Card } from "@/shared/ui/card";
import { CommandLink } from "@/shared/ui/command-link";
import { Selectable } from "@/shared/ui/selectable";
import { useChannelList } from "../use-cases/use-channel-list.use-case";

export function ChannelListView() {
	const { viewModel, handlers } = useChannelList();
	return (
		<div className="flex flex-col gap-4">
			<h1 className="font-semibold text-2xl">{translate("channels.title")}</h1>
			{viewModel.isEmpty ? (
				<p className="text-ink-muted">{translate("channels.empty")}</p>
			) : (
				<ul aria-label={translate("channels.title")} className="flex flex-col gap-2">
					{viewModel.items.map((item) => (
						<Selectable
							key={item.id}
							selected={item.id === viewModel.selectedId}
							onSelect={() => handlers.onSelect(item.id)}
							className="group rounded-panel"
						>
							<CommandLink href={paths.channel(item.name)} className="block">
								<Card className="flex flex-col gap-1 hover:bg-hover group-data-[selected=true]:bg-selected">
									<span className="font-medium">{item.label}</span>
									{item.topic && <span className="text-ink-muted text-sm">{item.topic}</span>}
								</Card>
							</CommandLink>
						</Selectable>
					))}
				</ul>
			)}
		</div>
	);
}
