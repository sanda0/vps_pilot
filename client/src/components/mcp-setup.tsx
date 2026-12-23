import { claudeCodeCommand, claudeDesktopConfig, mcpUrl } from "@/lib/mcp-setup";
import { CopyBox } from "@/components/copy-box";
import { Tabs, TabsContent, TabsList, TabsTrigger } from "@/components/ui/tabs";

// A new token and how to connect with it, per MCP client.
export function McpSetup({ token }: { token: string }) {
  const url = mcpUrl();
  return (
    <Tabs defaultValue="code" className="min-w-0">
      <TabsList>
        <TabsTrigger value="code">Claude Code</TabsTrigger>
        <TabsTrigger value="desktop">Claude Desktop</TabsTrigger>
        <TabsTrigger value="other">Other</TabsTrigger>
      </TabsList>
      <TabsContent value="code" className="grid gap-2">
        <p className="text-sm text-muted-foreground">Run this on the machine where you use Claude Code:</p>
        <CopyBox text={claudeCodeCommand(url, token)} label="Copy command" />
      </TabsContent>
      <TabsContent value="desktop" className="grid gap-2">
        <p className="text-sm text-muted-foreground">
          In Claude Desktop, open Settings → Developer → Edit Config, add this server, then restart the app. It needs
          Node.js.
        </p>
        <CopyBox text={claudeDesktopConfig(url, token)} label="Copy config" />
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
