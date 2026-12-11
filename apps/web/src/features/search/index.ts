// Public surface of the search feature (#314, #403): search is a view of the command centre, registered through
// `searchCommandView`. The command centre's root never lists search results (#648): it only offers to open the view.

export { searchCommandView, searchFeature } from "./search.feature";
