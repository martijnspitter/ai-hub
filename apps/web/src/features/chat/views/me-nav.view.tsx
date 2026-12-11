import { translate } from "@/core/i18n/translate";
import { Badge } from "@/shared/ui/badge";
import { Icon } from "@/shared/ui/icon";
import { NavRow, navRowControl } from "@/shared/ui/nav-row";
import { useMeNav } from "../use-cases/use-me-nav.use-case";
import { SpaceLinkView } from "./space-link.view";

/** The sidebar's entry for the conversation with your own agent. */
export function MeNavView() {
	const { viewModel } = useMeNav();
	return (
		<NavRow level={0} lead={<Icon name="agent" />}>
			<SpaceLinkView link={{ kind: "self" }} className={navRowControl}>
				<span className="flex min-w-0 items-center gap-2">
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
		</NavRow>
	);
}
