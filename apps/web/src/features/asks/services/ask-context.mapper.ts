import { translate } from "@/core/i18n/translate";
import type { AskContextViewModel, AskDetails } from "../types/ask.types";

/**
 * The context of an ask for its card (#621), shared by the chat's approval card and the inbox item. Null when the asker
 * handed over nothing, so people's asks have no "Show context". `label` is how an option reads on its button.
 */
export function toAskContextViewModel(
	askId: string,
	detail: AskDetails | undefined | null,
	view: { readonly expanded: boolean; readonly narrow: boolean },
	label: (option: string) => string,
): AskContextViewModel | null {
	if (!detail) {
		return null;
	}
	return {
		askId,
		expanded: view.expanded,
		sheet: view.narrow,
		recommendation: detail.recommendation,
		context: detail.context,
		options: detail.analyses.map(({ option, analysis }) => ({
			key: option,
			label: label(option),
			analysis,
		})),
		noCodeReason: detail.noCodeReason
			? translate("asks.context.noCode", { reason: detail.noCodeReason })
			: null,
	};
}
