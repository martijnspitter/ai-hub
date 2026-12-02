import { createAction } from "@reduxjs/toolkit";

/**
 * A view scope ended: the view that owned it unmounted. A use case that keeps state for one view (a draft, a load's
 * status, an answer waiting for confirmation) keys it by a scope (`useId()`), and slices drop that state here, so it
 * lives exactly as long as the view.
 */
export const viewScopeEnded = createAction<string>("viewScope/ended");
