// Public surface of the diffs-standin feature (#443): only the feature, which binds the stand-in adapter; its fixtures are
// the workshop's samples too (`diffFixtures`).

export { fixtureDiffs } from "./adapters/diff-fixtures";
export { diffsStandinFeature } from "./diffs-standin.feature";
export { toDiffDocument } from "./services/diff-document.mapper";
