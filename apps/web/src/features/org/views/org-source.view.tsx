import { Badge } from "@/shared/ui/badge";
import type { OrgSourceViewModel } from "../types/org.types";

/** Where a setting comes from: set by the server's environment (read-only here), set in the web app, or not set. */
export function OrgSourceView({ source }: { source: OrgSourceViewModel }) {
	return (
		<Badge tone={source.source === "env" ? "warning" : "neutral"} data-source={source.source}>
			{source.label}
		</Badge>
	);
}
