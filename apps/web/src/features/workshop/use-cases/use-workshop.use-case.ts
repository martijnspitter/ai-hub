import { translate } from "@/core/i18n/translate";

/** Sample data for the component workshop: the options, rows and notices the specimens are drawn with. */
export function useWorkshop() {
	return {
		viewModel: {
			options: [
				{ value: "gala", label: translate("workshop.sample.optionOne") },
				{ value: "fuji", label: translate("workshop.sample.optionTwo") },
				{ value: "pink", label: translate("workshop.sample.optionThree") },
			],
			units: ["1", "2", "3", "4", "5", "6", "7", "8"],
			rows: [
				{
					id: "r1",
					title: translate("workshop.sample.rowOne"),
					subtitle: translate("workshop.sample.rowSubtitle"),
				},
				{
					id: "r2",
					title: translate("workshop.sample.rowTwo"),
					subtitle: translate("workshop.sample.rowSubtitle"),
				},
				{
					id: "r3",
					title: translate("workshop.sample.rowThree"),
					subtitle: translate("workshop.sample.rowSubtitle"),
				},
			],
		},
		handlers: {},
	};
}
