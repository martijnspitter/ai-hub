import { Badge } from "@/shared/ui/badge";
import { useDevBadge } from "../use-cases/use-dev-badge.use-case";

export function DevBadgeView() {
	const { viewModel } = useDevBadge();
	return viewModel.devMode ? <Badge tone="warning">{viewModel.label}</Badge> : null;
}
