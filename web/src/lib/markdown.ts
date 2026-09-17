export function normalizeStreamedMarkdown(markdown: string): string {
  return markdown
    .replace(/\r\n/g, "\n")
    .replace(/([.!?])(?=\p{Lu})/gu, "$1\n\n")
    .replace(/([^\n#])(?=#{1,6}\s)/g, "$1\n\n")
    .replace(/\n{3,}/g, "\n\n")
    .trimStart();
}
