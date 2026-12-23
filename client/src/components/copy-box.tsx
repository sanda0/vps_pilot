import { useRef, useState } from "react";
import { Check, Copy } from "lucide-react";
import { Button } from "@/components/ui/button";

// Copies the text of `el`. Browsers only offer navigator.clipboard over HTTPS
// or on localhost, so a hub on plain HTTP falls back to selecting the text; if
// even that copy is refused, the selection is left for Ctrl+C.
async function copyText(el: HTMLElement): Promise<boolean> {
  try {
    await navigator.clipboard.writeText(el.textContent ?? "");
    return true;
  } catch {
    const selection = window.getSelection();
    selection?.selectAllChildren(el);
    const copied = document.execCommand("copy");
    if (copied) selection?.removeAllRanges();
    return copied;
  }
}

// Monospace text with a copy button.
export function CopyBox({ text, label }: { text: string; label: string }) {
  const ref = useRef<HTMLPreElement>(null);
  const [copied, setCopied] = useState(false);

  const copy = async () => {
    if (ref.current) setCopied(await copyText(ref.current));
  };

  return (
    <div className="relative">
      <pre
        ref={ref}
        className="p-3 pr-12 overflow-x-auto font-mono text-xs rounded-md bg-muted whitespace-pre-wrap break-all"
      >
        {text}
      </pre>
      <Button type="button" size="icon" variant="ghost" className="absolute top-1 right-1" aria-label={label} onClick={copy}>
        {copied ? <Check className="w-4 h-4" /> : <Copy className="w-4 h-4" />}
      </Button>
    </div>
  );
}
