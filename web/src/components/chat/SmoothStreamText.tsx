"use client";

import { useSmoothStream } from "./useSmoothStream";
import { MarkdownView } from "./ChatSurface";

// Progressive word-by-word reveal of a streaming markdown section.
// `active` = this section is currently streaming. When inactive, renders full.
export function SmoothStreamText({
  markdown,
  active,
  headingPrefix,
  onRefClick,
}: {
  markdown: string;
  active: boolean;
  headingPrefix?: string;
  onRefClick?: (roleName: string) => void;
}) {
  const { text, revealing } = useSmoothStream(markdown, active);
  return (
    <div className={`smooth-stream${revealing ? " revealing" : ""}`}>
      <MarkdownView markdown={text} headingPrefix={headingPrefix} onRefClick={onRefClick} />
    </div>
  );
}
