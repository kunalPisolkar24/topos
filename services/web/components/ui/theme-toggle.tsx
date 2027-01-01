"use client";

import { useTheme } from "next-themes";

import { AnimatedThemeToggler } from "@/components/ui/animated-theme-toggler";
import { buttonVariants } from "@/components/ui/button";
import { cn } from "@/lib/utils";

export function ThemeToggle() {
  const { setTheme, resolvedTheme } = useTheme();

  return (
    <AnimatedThemeToggler
      aria-label="Toggle theme"
      className={cn(
        buttonVariants({ variant: "ghost", size: "icon" }),
        "rounded-full border border-blue-500/60 bg-black/5 text-foreground dark:border-purple-400/60 dark:bg-white/10"
      )}
      theme={resolvedTheme === "dark" ? "dark" : "light"}
      onThemeChange={setTheme}
    />
  );
}
