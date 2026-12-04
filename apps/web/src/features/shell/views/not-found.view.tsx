import { translate } from "@/core/i18n/translate";
import { paths } from "@/shared/lib/paths";
import { Button } from "@/shared/ui/button";
import { CommandLink } from "@/shared/ui/command-link";

export function NotFoundView() {
	return (
		<div className="flex max-w-xl flex-col items-start gap-3">
			<h1 className="font-semibold text-2xl">{translate("notFound.title")}</h1>
			<Button asChild variant="primary">
				<CommandLink href={paths.me}>{translate("notFound.home")}</CommandLink>
			</Button>
		</div>
	);
}
