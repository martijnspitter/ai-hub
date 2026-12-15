// Public surface of the workshop: a dev-only page that shows every component in every state (#214), mounted by the
// router (and its command view demos, #403, by the bootstrap) only in the dev server and with VITE_WORKSHOP=1 (e2e).

export { WorkshopView } from "./views/workshop.view";
export { registerWorkshopFeature, workshopCommandViews } from "./workshop.feature";
