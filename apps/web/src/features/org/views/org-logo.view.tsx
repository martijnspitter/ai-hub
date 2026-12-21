import { Logo } from "@/shared/ui/logo";
import { useOrgName } from "../use-cases/use-org-name.use-case";

/** The wordmark of the sign-in page and the sidebar: the Org's name beside the mark, the product's name while it has none. */
export function OrgLogoView() {
	const { viewModel } = useOrgName();
	return <Logo name={viewModel.name} />;
}
