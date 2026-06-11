// Minimal, safe markdown renderer for comment bodies: escapes HTML first, then
// applies a small set of inline rules (bold, italic, code, links) and newlines.

function escapeHtml(s: string): string {
  return s
    .replace(/&/g, "&amp;")
    .replace(/</g, "&lt;")
    .replace(/>/g, "&gt;")
    .replace(/"/g, "&quot;");
}

function renderInline(escaped: string): string {
  return escaped
    .replace(/`([^`]+)`/g, '<code class="rounded bg-muted px-1 py-0.5 text-[0.85em]">$1</code>')
    .replace(/\*\*([^*]+)\*\*/g, "<strong>$1</strong>")
    .replace(/\*([^*]+)\*/g, "<em>$1</em>")
    // Only http(s) links are linkified.
    .replace(
      /\[([^\]]+)\]\((https?:\/\/[^\s)]+)\)/g,
      '<a href="$2" target="_blank" rel="noopener noreferrer" class="text-primary underline">$1</a>',
    );
}

export function Markdown({ children }: { children: string }) {
  const html = renderInline(escapeHtml(children)).replace(/\n/g, "<br/>");
  return (
    <div
      className="text-sm leading-relaxed break-words"
      // Safe: input was HTML-escaped before the limited rule set was applied.
      dangerouslySetInnerHTML={{ __html: html }}
    />
  );
}
