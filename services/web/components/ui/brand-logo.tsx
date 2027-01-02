import Link from "next/link";
import { Waypoints } from "lucide-react";
import { cn } from "cn";

const textSizes = {
  sm: "text-xl",
  nav: "text-2xl",
  md: "text-3xl",
  lg: "text-4xl",
};

const tileSizes = {
  sm: "size-7",
  nav: "size-9",
  md: "size-11",
  lg: "size-14",
};

const iconSizes = {
  sm: "size-4",
  nav: "size-5",
  md: "size-6",
  lg: "size-8",
};

interface BrandLogoProps {
  size?: keyof typeof textSizes;
  showWordmark?: boolean;
  href?: string;
  className?: string;
}

export function BrandLogo({
  size = "md",
  showWordmark = true,
  href = "/",
  className,
}: BrandLogoProps) {
  return (
    <Link
      href={href}
      className={cn(
        "group inline-flex items-center gap-3 text-foreground transition-colors hover:text-primary",
        className,
      )}
    >
      <span
        className={cn(
          tileSizes[size],
          "flex shrink-0 items-center justify-center bg-primary text-primary-foreground ring-1 ring-primary/35 transition-colors group-hover:bg-primary/90",
        )}
      >
        <Waypoints className={cn(iconSizes[size], "shrink-0")} aria-hidden="true" />
      </span>
      {showWordmark && (
        <span
          className={cn(
            "inline-block font-mono font-medium uppercase leading-none tracking-[0.18em] whitespace-nowrap",
            textSizes[size],
          )}
        >
          Topos
        </span>
      )}
    </Link>
  );
}
