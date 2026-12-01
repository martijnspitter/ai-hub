import { Link } from "@tanstack/react-router";
import { translate } from "@/core/i18n/translate";
import { Button } from "@/shared/ui/button";

export function NotFoundView() {
	return (
		<div className="flex max-w-xl flex-col items-start gap-3">
			<h1 className="font-semibold text-2xl">{translate("notFound.title")}</h1>
			<Button asChild variant="primary">
				<Link to="/me">{translate("notFound.home")}</Link>
			</Button>
		</div>
	);
}
