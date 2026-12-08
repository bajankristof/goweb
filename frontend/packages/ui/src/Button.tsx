import type { ComponentProps } from "react";

import { cn } from "./cn";

const variants = {
  primary:
    "bg-primary text-primary-foreground shadow-md shadow-primary/15 hover:brightness-110",
  outline:
    "glass bg-card hover:bg-accent hover:text-accent-foreground active:bg-accent/70",
  ghost: "hover:bg-accent hover:text-accent-foreground",
};

export type ButtonProps = ComponentProps<"button"> & {
  variant?: keyof typeof variants;
};

export function Button({
  variant = "primary",
  className,
  type = "button",
  ...props
}: ButtonProps) {
  return (
    <button
      type={type}
      className={cn(
        "inline-flex items-center justify-center gap-2 rounded-lg px-4 py-2 font-medium text-sm transition-all focus-visible:outline-2 focus-visible:outline-offset-2 disabled:pointer-events-none disabled:opacity-50",
        variants[variant],
        className,
      )}
      {...props}
    />
  );
}
