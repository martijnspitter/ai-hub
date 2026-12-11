import type { ReactNode } from "react";
import { cx } from "../lib/cx";
import { Avatar, type AvatarProps } from "./avatar";
import { CommandLink } from "./command-link";
import { Popover } from "./popover";
import { Tooltip } from "./tooltip";

interface AvatarRowPerson {
	readonly key: string;
	readonly name: string;
	/** "@anna": shown beside the name on hover and focus. */
	readonly handle: string;
	readonly shape: AvatarProps["shape"];
	readonly initials?: string | null;
	/** The unit colour ("1"–"8"). */
	readonly unit: string;
	/** Where the avatar leads (an agent's profile); without it the avatar only shows who it is. */
	readonly href?: string | null;
}

export interface AvatarRowProps {
	/** The first ones, as avatars. */
	readonly shown: readonly AvatarRowPerson[];
	/** The rest: `+n`, which opens a popover with them. */
	readonly more: readonly AvatarRowPerson[];
	/** What the row is, for assistive technology ("People"). */
	readonly label: string;
	/** "+3". */
	readonly moreText: string;
	/** What `+3` says to assistive technology ("3 more people"). */
	readonly moreLabel: string;
	/** After the avatars on the same row ("Add someone"). */
	readonly children?: ReactNode;
	readonly className?: string;
}

const markClass =
	"inline-flex shrink-0 items-center rounded-control focus-visible:outline-2 focus-visible:outline-focus max-md:min-h-11 max-md:min-w-11 max-md:justify-center";

/** One avatar with its name and handle on hover and focus; an agent's leads to its profile. */
function PersonMark({ person }: { person: AvatarRowPerson }) {
	const name = `${person.name} ${person.handle}`;
	const mark = <Avatar shape={person.shape} initials={person.initials ?? null} />;
	return (
		<li data-unit={person.unit} className="flex">
			<Tooltip label={name}>
				{person.href ? (
					<CommandLink href={person.href} aria-label={name} className={markClass}>
						{mark}
					</CommandLink>
				) : (
					<button type="button" aria-label={name} className={cx(markClass, "cursor-default")}>
						{mark}
					</button>
				)}
			</Tooltip>
		</li>
	);
}

/** A person of the overflow popover: the avatar, the name and the handle. */
function PersonLine({ person }: { person: AvatarRowPerson }) {
	const text = (
		<>
			<span className="font-medium">{person.name}</span>
			<span className="text-ink-muted">{person.handle}</span>
		</>
	);
	return (
		<li data-unit={person.unit} className="flex items-center gap-2 text-sm">
			<Avatar shape={person.shape} initials={person.initials ?? null} />
			{person.href ? (
				<CommandLink
					href={person.href}
					className="flex flex-wrap gap-x-2 hover:underline max-md:min-h-11 max-md:items-center"
				>
					{text}
				</CommandLink>
			) : (
				<span className="flex flex-wrap gap-x-2">{text}</span>
			)}
		</li>
	);
}

/**
 * Small avatars in one row: round for people, hexagons for agents (`Avatar`). The first ones show, the rest are behind
 * `+n`, a popover that lists them. Hovering or focusing an avatar says the name and handle. A row of avatars that
 * wraps rather than overflows: it lives in a narrow panel.
 */
export function AvatarRow({
	shown,
	more,
	label,
	moreText,
	moreLabel,
	children,
	className,
}: AvatarRowProps) {
	return (
		<div className={cx("flex flex-wrap items-center gap-x-1 gap-y-1", className)}>
			{shown.length > 0 && (
				<ul aria-label={label} data-avatar-row className="flex flex-wrap items-center gap-x-0.5">
					{shown.map((person) => (
						<PersonMark key={person.key} person={person} />
					))}
					{more.length > 0 && (
						<li className="flex">
							<Popover
								trigger={
									<button
										type="button"
										aria-label={moreLabel}
										data-avatar-more
										className="inline-flex h-6 shrink-0 items-center rounded-full bg-surface-sunken px-2 font-medium text-ink-muted text-xs hover:text-ink focus-visible:outline-2 focus-visible:outline-focus max-md:min-h-11"
									>
										{moreText}
									</button>
								}
								title={label}
							>
								<ul className="flex flex-col gap-1.5">
									{more.map((person) => (
										<PersonLine key={person.key} person={person} />
									))}
								</ul>
							</Popover>
						</li>
					)}
				</ul>
			)}
			{children}
		</div>
	);
}
