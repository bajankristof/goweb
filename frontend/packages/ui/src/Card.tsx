import type { ComponentProps } from "react";

import { cn } from "./cn";

export type CardProps = ComponentProps<"div">;

export function Card({ className, ...props }: CardProps) {
  return (
    <div
      className={cn(
        "glass rounded-2xl bg-card p-6 text-card-foreground",
        className,
      )}
      {...props}
    />
  );
}
