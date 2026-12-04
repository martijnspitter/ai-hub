import type { IconName } from "@/shared/ui/icon";

/** A place the sidebar links to. */
export interface NavPlaceViewModel {
	readonly to: string;
	readonly label: string;
	readonly icon: IconName;
}
