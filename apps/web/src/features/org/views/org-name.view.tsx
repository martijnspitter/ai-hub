import { useOrgName } from "../use-cases/use-org-name.use-case";

/** The Org's name as text, or what the caller says when it has none (`fallback`, translated by the caller). */
export function OrgNameView({ fallback }: { fallback: string }) {
	const { viewModel } = useOrgName();
	return <>{viewModel.named ? viewModel.name : fallback}</>;
}
