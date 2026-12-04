import { translate } from "@/core/i18n/translate";
import { paths } from "@/shared/lib/paths";
import { Badge } from "@/shared/ui/badge";
import { CommandLink } from "@/shared/ui/command-link";
import { useDirectList } from "../use-cases/use-direct-list.use-case";

/** All your direct conversations (the sidebar shows only the starred and unread ones). */
export function DirectListView() {
	const { viewModel } = useDirectList();
	if (viewModel.conversations.length === 0) {
		return null;
	}
	return (
		<section aria-label={viewModel.title} className="flex max-w-xl flex-col gap-2">
			<h2 className="font-medium text-ink-muted text-sm">{viewModel.title}</h2>
			<ul className="flex flex-col gap-1">
				{viewModel.conversations.map((conversation) => (
					<li key={conversation.id}>
						<CommandLink
							href={paths.conversation(conversation.id)}
							className="flex items-center justify-between gap-2 rounded-control px-3 py-2 hover:bg-hover"
						>
							<span className="truncate">{conversation.label}</span>
							{conversation.unread > 0 && (
								<Badge
									tone="accent"
									aria-label={translate("chat.unread", { count: conversation.unread })}
								>
									{conversation.unread}
								</Badge>
							)}
						</CommandLink>
					</li>
				))}
			</ul>
		</section>
	);
}
