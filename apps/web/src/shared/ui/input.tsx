import { Input as BaseInput } from "@base-ui/react/input";
import type { ComponentProps } from "react";
import { cx } from "../lib/cx";
import { fieldClass } from "./field-styles";

/** A single-line text field. Pass `aria-label` or label it with a `<label>`; invalid fields get a danger border. */
export function Input({
	className,
	...props
}: Omit<ComponentProps<typeof BaseInput>, "className"> & { className?: string }) {
	return <BaseInput className={cx(fieldClass, className)} {...props} />;
}
