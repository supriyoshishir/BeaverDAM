"use client";

import * as React from "react";

import { cn } from "@/lib/utils";

interface AvatarProps extends React.ComponentProps<"span"> {
  src?: string | null;
  alt?: string;
  fallback: string;
}

/** Minimal avatar: shows the image if it loads, otherwise initials. */
function Avatar({ src, alt, fallback, className, ...props }: AvatarProps) {
  const [errored, setErrored] = React.useState(false);
  const showImg = src && !errored;

  return (
    <span
      data-slot="avatar"
      className={cn(
        "relative inline-flex size-8 shrink-0 items-center justify-center overflow-hidden rounded-full bg-muted text-xs font-medium text-muted-foreground select-none",
        className,
      )}
      {...props}
    >
      {showImg ? (
        // eslint-disable-next-line @next/next/no-img-element
        <img
          src={src}
          alt={alt ?? ""}
          className="size-full object-cover"
          onError={() => setErrored(true)}
        />
      ) : (
        fallback
      )}
    </span>
  );
}

export { Avatar };
