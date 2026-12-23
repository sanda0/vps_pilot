import * as React from "react"
import {
  FolderGit2,
  Server,
  Settings2,
} from "lucide-react"

import { NavMain } from "@/components/nav-main"
import { NavUser } from "@/components/nav-user"

import {
  Sidebar,
  SidebarContent,
  SidebarFooter,
  SidebarHeader,
  SidebarMenuButton,
  SidebarRail,
} from "@/components/ui/sidebar"
import { userAtom, User } from "@/atoms/user"
import { useAtom } from "jotai"
import { roleAllows } from "@/lib/roles"

const data = {
  navMain: [
    {
      title: "Nodes",
      url: "/nodes",
      icon: Server,
    },
    {
      title: "Projects",
      url: "/projects",
      icon: FolderGit2
    },
    {
      title: "Settings",
      url: "#",
      icon: Settings2,
      items: [
        {
          title: "API tokens",
          url: "/api-tokens",
        },
        {
          title: "Users",
          url: "/users",
          adminOnly: true,
        },
        {
          title: "Notifications",
          url: "/notifications",
          adminOnly: true,
        },
        {
          title: "Audit log",
          url: "/audit-log",
          adminOnly: true,
        },
      ],
    },
  ],
}

export function AppSidebar({ ...props }: React.ComponentProps<typeof Sidebar>) {

  const [user] = useAtom<User | null>(userAtom)
  const userName = user?.username?.trim() || user?.email?.trim() || ""
  const userEmail = user?.email?.trim() || ""
  const isAdmin = roleAllows(user?.role, "admin")
  const navMain = data.navMain.map((item) => ({
    ...item,
    items: item.items?.filter((sub) => isAdmin || !sub.adminOnly),
  }))
  
  return (
    <Sidebar collapsible="icon" {...props}>
      <SidebarHeader>
        <SidebarMenuButton
          size="lg"
          className="data-[state=open]:bg-sidebar-accent data-[state=open]:text-sidebar-accent-foreground"
        >
          {/* Same wordmark as the website: a ">_" prompt, then the name. */}
          <div className="flex items-center justify-center font-mono font-bold aspect-square size-8 text-[hsl(var(--viz-1))]" aria-hidden="true">
            &gt;<span className="wordmark-cursor">_</span>
          </div>
          <span className="flex-1 font-semibold tracking-tight truncate">VPS Pilot</span>

        </SidebarMenuButton>
      </SidebarHeader>
      <SidebarContent>
        <NavMain items={navMain} />
      </SidebarContent>
      <SidebarFooter>
        <NavUser user={{ name: userName, email: userEmail, role: user?.role }} />
      </SidebarFooter>
      <SidebarRail />
    </Sidebar>
  )
}
