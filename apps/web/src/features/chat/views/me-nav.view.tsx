import { translate } from "@/core/i18n/translate";
import { Badge } from "@/shared/ui/badge";
import { Icon } from "@/shared/ui/icon";
import { useMeNav } from "../use-cases/use-me-nav.use-case";
import { SpaceLinkView } from "./space-link.view";

/** The sidebar's entry for the conversation with your own agent. */
export function MeNavView() {
	const { viewModel } = useMeNav();
	return (
		<SpaceLinkView
			link={{ kind: "self" }}
			className="flex items-center justify-between gap-2 rounded-control px-2 py-1 text-ink-muted hover:bg-hover hover:text-ink"
			activeClassName="bg-selected font-medium text-ink"
		>
			<span className="flex items-center gap-2 truncate">
				<Icon name="agent" />
				<span className="truncate">{viewModel.label}</span>
				{viewModel.subtitle && (
					<span className="truncate text-ink-muted text-xs">{viewModel.subtitle}</span>
				)}
			</span>
			{viewModel.unread > 0 && (
				<Badge tone="accent" aria-label={translate("chat.unread", { count: viewModel.unread })}>
					{viewModel.unread}
				</Badge>
			)}
		</SpaceLinkView>
	);
}
