// The look shared by every text control (input, textarea, select trigger, combobox input): one place, so they match.
// Only the border eases (hover); the background must not, or a theme change leaves a light box behind for 150ms (#416).
export const fieldClass =
	"w-full rounded-control border border-line bg-surface px-2.5 py-1.5 text-ink text-sm placeholder:text-ink-muted " +
	"outline-none transition-[border-color] hover:border-ink-muted focus-visible:border-focus focus-visible:outline-2 " +
	"focus-visible:outline-focus focus-visible:-outline-offset-1 disabled:pointer-events-none disabled:opacity-50 " +
	"aria-invalid:border-danger data-[invalid]:border-danger";

/** Popups (select, combobox, menu, popover, tooltip): the overlay step of the elevation ladder. */
export const popupClass =
	"rounded-overlay border border-line bg-surface text-ink shadow-overlay outline-none " +
	"transition-[opacity,transform] duration-[var(--duration-base)] data-[starting-style]:scale-[0.98] " +
	"data-[starting-style]:opacity-0 data-[ending-style]:scale-[0.98] data-[ending-style]:opacity-0";

/** A row inside a popup: the highlighted one (keyboard or pointer) is `selected`. */
export const popupItemClass =
	"flex cursor-default select-none items-center gap-2 rounded-control px-2 py-1 text-sm outline-none " +
	"data-[highlighted]:bg-selected data-[disabled]:opacity-50";
