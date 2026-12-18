// A link that goes through the command bus (ADR-0033, #220). It is a real `<a href>` (middle click, open in a new
// tab, copy link, screen readers) but a plain click doesn't let the browser or the router navigate: it asks the
// app to open the path, which runs the `nav.open` action → `NavigateCommand`. shared never imports core, so the app
// provides what "open" means (`NavigationProvider`, core/adapters/navigation.adapter.tsx).
import {
	type AnchorHTMLAttributes,
	createContext,
	type MouseEvent,
	type ReactNode,
	use,
} from "react";
import { cx } from "../lib/cx";

export interface Navigation {
	/** Opens an app path: the app runs the `nav.open` action. */
	readonly open: (path: string) => void;
	/** The path the app shows now (without the query), to mark the link that leads there. */
	readonly currentPath: string;
}

const NavigationContext = createContext<Navigation | null>(null);

export function NavigationContextProvider({
	navigation,
	children,
}: {
	navigation: Navigation;
	children: ReactNode;
}) {
	return <NavigationContext value={navigation}>{children}</NavigationContext>;
}

export interface CommandLinkProps
	extends Omit<AnchorHTMLAttributes<HTMLAnchorElement>, "href" | "className"> {
	/** The app path it leads to (`/channels/dev`). */
	readonly href: string;
	readonly className?: string;
	/** Added while the app shows this path (or, unless `exact`, a path below it). */
	readonly activeClassName?: string;
	/** Active only on exactly this path. Always so for `/`. */
	readonly exact?: boolean;
	/** Says itself whether it is the current item (links that differ only by their query, like the files of a diff, share a path). */
	readonly current?: boolean;
}

/** Whether `current` is `href` or (unless `exact`) below it. */
export function isActivePath(href: string, current: string, exact = false): boolean {
	const path = href.split(/[?#]/)[0] ?? href;
	const trimmed = (value: string) => (value.length > 1 ? value.replace(/\/+$/, "") : value);
	const target = trimmed(path);
	const here = trimmed(current);
	return here === target || (!exact && target !== "/" && here.startsWith(`${target}/`));
}

/** True for a click the browser should handle itself: another button, a modifier key, a new tab or window. */
function isBrowserClick(event: MouseEvent<HTMLAnchorElement>): boolean {
	return (
		event.button !== 0 ||
		event.metaKey ||
		event.ctrlKey ||
		event.shiftKey ||
		event.altKey ||
		(event.currentTarget.target !== "" && event.currentTarget.target !== "_self")
	);
}

export function CommandLink({
	href,
	className,
	activeClassName,
	exact,
	current,
	onClick,
	children,
	...props
}: CommandLinkProps) {
	const navigation = use(NavigationContext);
	const active = navigation ? isActivePath(href, navigation.currentPath, exact) : false;
	return (
		<a
			{...props}
			href={href}
			aria-current={
				current === undefined ? (active ? "page" : undefined) : current ? "true" : undefined
			}
			className={cx(className, active && activeClassName)}
			onClick={(event) => {
				onClick?.(event);
				if (event.defaultPrevented || !navigation || isBrowserClick(event)) {
					return;
				}
				event.preventDefault();
				navigation.open(href);
			}}
		>
			{children}
		</a>
	);
}
