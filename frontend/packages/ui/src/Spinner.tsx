import { cn } from "./cn";

export type SpinnerProps = {
  className?: string;
  label?: string;
};

export function Spinner({ className, label = "Loading" }: SpinnerProps) {
  return (
    <output
      aria-label={label}
      className={cn(
        "block size-8 animate-spin rounded-full border-4 border-muted border-t-primary",
        className,
      )}
    />
  );
}
