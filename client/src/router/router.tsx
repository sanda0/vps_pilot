import LoginPage from "@/pages/auth/login";
import DashboardLayout from "@/pages/layout/DashbordLayout";
import RootLayout from "@/pages/layout/root";
import {
  createBrowserRouter,
  createRoutesFromElements,
  Route,
} from "react-router";
import ProtectedRoute from "./protectedRoute";
import NodesIndex from "@/pages/nodes";
import NodeView from "@/pages/nodes/view";
import ProjectsListPage from "@/pages/projects";
import ProjectDetailsPage from "@/pages/projects/[id]";
import UsersPage from "@/pages/users";
import NotificationsPage from "@/pages/notifications";
import ApiTokensPage from "@/pages/api-tokens";
import AuditLogPage from "@/pages/audit-log";

const router = createBrowserRouter(
  createRoutesFromElements(
    <Route path="/" element={<RootLayout></RootLayout>}>
      <Route path="login" element={<LoginPage></LoginPage>}></Route>

      <Route element={<ProtectedRoute></ProtectedRoute>}>
        <Route path="" element={<DashboardLayout></DashboardLayout>}>
          <Route path="nodes" element={<NodesIndex></NodesIndex>}></Route>
          <Route path="nodes/:id" element={<NodeView></NodeView>}></Route>

          <Route
            path="projects"
            element={<ProjectsListPage></ProjectsListPage>}
          ></Route>
          <Route
            path="projects/:id"
            element={<ProjectDetailsPage></ProjectDetailsPage>}
          ></Route>
          <Route path="users" element={<UsersPage></UsersPage>}></Route>
          <Route path="notifications" element={<NotificationsPage></NotificationsPage>}></Route>
          <Route path="api-tokens" element={<ApiTokensPage></ApiTokensPage>}></Route>
          <Route path="audit-log" element={<AuditLogPage></AuditLogPage>}></Route>
        </Route>
      </Route>
    </Route>,
  ),
);

export default router;
