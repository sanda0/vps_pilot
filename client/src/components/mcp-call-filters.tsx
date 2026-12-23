import { useEffect, useState } from "react";
import { McpCallFilter, NO_FILTER } from "@/types/mcp-call";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from "@/components/ui/select";

// Select items can't have an empty value.
const ANY = "any";

interface FilterInputProps {
  label: string;
  value: string;
  options: string[];
  onCommit: (value: string) => void;
}

// Free text with suggestions: the log keeps names of removed users, and tools
// a client asked for that don't exist. Applies on Enter or when left.
function FilterInput({ label, value, options, onCommit }: FilterInputProps) {
  const [draft, setDraft] = useState(value);
  useEffect(() => setDraft(value), [value]); // e.g. cleared
  const id = `filter-${label.toLowerCase()}`;
  const commit = () => draft.trim() !== value && onCommit(draft.trim());
  return (
    <>
      <Input
        value={draft}
        list={id}
        placeholder={`Any ${label.toLowerCase()}`}
        aria-label={label}
        className="w-48"
        onChange={(e) => setDraft(e.target.value)}
        onBlur={commit}
        onKeyDown={(e) => e.key === "Enter" && commit()}
      />
      <datalist id={id}>
        {options.map((o) => (
          <option key={o} value={o} />
        ))}
      </datalist>
    </>
  );
}

interface McpCallFiltersProps {
  filter: McpCallFilter;
  usernames: string[];
  tools: string[];
  onChange: (filter: McpCallFilter) => void;
}

export function McpCallFilters({ filter, usernames, tools, onChange }: McpCallFiltersProps) {
  const active = filter.username || filter.tool || filter.result;
  return (
    <div className="flex flex-wrap items-center gap-2">
      <FilterInput
        label="User"
        value={filter.username}
        options={usernames}
        onCommit={(username) => onChange({ ...filter, username })}
      />
      <FilterInput
        label="Tool"
        value={filter.tool}
        options={tools}
        onCommit={(tool) => onChange({ ...filter, tool })}
      />
      <Select
        value={filter.result || ANY}
        onValueChange={(v) => onChange({ ...filter, result: v === ANY ? "" : (v as McpCallFilter["result"]) })}
      >
        <SelectTrigger className="w-36" aria-label="Result">
          <SelectValue />
        </SelectTrigger>
        <SelectContent>
          <SelectItem value={ANY}>Any result</SelectItem>
          <SelectItem value="ok">OK</SelectItem>
          <SelectItem value="refused">Refused</SelectItem>
          <SelectItem value="error">Error</SelectItem>
        </SelectContent>
      </Select>
      {active && (
        <Button variant="ghost" onClick={() => onChange(NO_FILTER)}>
          Clear
        </Button>
      )}
    </div>
  );
}
