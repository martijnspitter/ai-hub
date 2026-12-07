// Public surface of the workshop: a dev-only page that shows every component in every state (#214). The router
// mounts it only in the dev server and in a build with VITE_WORKSHOP=1 (the e2e run); so does the bootstrap its command
// view demos (#403).

export { WorkshopView } from "./views/workshop.view";
export {
	registerWorkshopFeature,
	workshopCommandViews,
	workshopPath,
} from "./workshop.feature";
