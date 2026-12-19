// Public surface of the addressed feature (#833): who a direct conversation's messages are for. The chat's composer
// reads it (`useAddressed`) and draws its chips; the workshop's specimens draw the chips from the same view.

export { addressedFeature } from "./addressed.feature";
export { useAddressed } from "./use-cases/use-addressed.use-case";
export { AddressedChipsView } from "./views/addressed-chips.view";
