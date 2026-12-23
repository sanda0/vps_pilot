import { claudeCodeCommand, claudeDesktopConfig, claudeWebCanReach, mcpUrl } from "@/lib/mcp-setup";
import { CopyBox } from "@/components/copy-box";
import { Tabs, TabsContent, TabsList, TabsTrigger } from "@/components/ui/tabs";

// A new token and how to connect with it, per MCP client.
export function McpSetup({ token }: { token: string }) {
  const url = mcpUrl();
  return (
    <Tabs defaultValue="code" className="min-w-0">
      <TabsList className="h-auto flex-wrap">
        <TabsTrigger value="code">Claude Code</TabsTrigger>
        <TabsTrigger value="desktop">Claude Desktop</TabsTrigger>
        <TabsTrigger value="web">Claude web</TabsTrigger>
        <TabsTrigger value="other">Other</TabsTrigger>
      </TabsList>
      <TabsContent value="code" className="grid gap-2">
        <p className="text-sm text-muted-foreground">Run this on the machine where you use Claude Code:</p>
        <CopyBox text={claudeCodeCommand(url, token)} label="Copy command" />
      </TabsContent>
      <TabsContent value="desktop" className="grid gap-2">
        <p className="text-sm text-muted-foreground">
          In Claude Desktop, open Settings → Desktop app → Extensions → Edit config (Settings → Developer in older versions).
          Add this server, then quit and restart the app. It needs Node.js.
        </p>
        <CopyBox text={claudeDesktopConfig(url, token)} label="Copy config" />
      </TabsContent>
      <TabsContent value="web" className="grid gap-2">
        {!claudeWebCanReach(url) && (
          <p className="text-sm text-destructive">
            This won't work from the address you're using now. Claude connects from the internet, so the hub needs a
            public domain with HTTPS on port 443.
          </p>
        )}
        <p className="text-sm text-muted-foreground">
          For Claude in the browser and on your phone. On Claude's connectors page, choose Add → Add custom connector,
          and enter this address:
        </p>
        <CopyBox text={url} label="Copy connector address" />
        <p className="text-sm text-muted-foreground">
          As the sign-in method, choose API key, sent as Authorization: Bearer, and paste the token:
        </p>
        <CopyBox text={token} label="Copy API key" />
      </TabsContent>
      <TabsContent value="other" className="grid gap-2">
        <p className="text-sm text-muted-foreground">
          Any client that speaks MCP over HTTP: use this address, and send the token as a Bearer Authorization header.
        </p>
        <CopyBox text={url} label="Copy address" />
        <CopyBox text={token} label="Copy token" />
      </TabsContent>
    </Tabs>
  );
}
