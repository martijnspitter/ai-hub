// Public surface of the stars feature: which channels and direct conversations you starred, kept on the hub (#654, #663).
// Other features and the app shell import only from here.

export { useStarredRepository } from "./repositories/use-starred.repository";
export { starsFeature } from "./stars.feature";
export { useMoveLocalStars } from "./use-cases/use-move-local-stars.use-case";
export { SpaceStarView } from "./views/space-star.view";
