import { useEffect, useState } from "react";
import { useAtomValue } from "jotai";
import { KeyRound, Loader2, Trash2, UserPlus } from "lucide-react";
import { userAtom } from "@/atoms/user";
import { apiErrorMessage, usersApi } from "@/lib/api";
import { Role, roleAllows } from "@/lib/roles";
import { DashboardUser } from "@/types/user";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { AddUserDialog } from "@/components/add-user-dialog";
import { ResetPasswordDialog } from "@/components/reset-password-dialog";
import { RoleSelect } from "@/components/role-select";
import { useToast } from "@/hooks/use-toast";
import {
  AlertDialog,
  AlertDialogAction,
  AlertDialogCancel,
  AlertDialogContent,
  AlertDialogDescription,
  AlertDialogFooter,
  AlertDialogHeader,
  AlertDialogTitle,
} from "@/components/ui/alert-dialog";
import {
  Breadcrumb,
  BreadcrumbItem,
  BreadcrumbLink,
  BreadcrumbList,
  BreadcrumbPage,
  BreadcrumbSeparator,
} from "@/components/ui/breadcrumb";

const ROLE_HELP = "Viewers read everything. Operators also run commands, start backups, rescan projects and manage alerts. Admins also manage nodes, delete projects and manage users.";

export default function UsersPage() {
  const me = useAtomValue(userAtom);
  const isAdmin = roleAllows(me?.role, "admin");
  const [users, setUsers] = useState<DashboardUser[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);
  const [addOpen, setAddOpen] = useState(false);
  const [resetting, setResetting] = useState<DashboardUser | null>(null);
  const [removing, setRemoving] = useState<DashboardUser | null>(null);
  const { toast } = useToast();

  const failed = (err: unknown, fallback: string) =>
    toast({ variant: "destructive", title: "Error", description: apiErrorMessage(err, fallback) });

  const changeRole = async (u: DashboardUser, role: Role) => {
    try {
      const updated = await usersApi.setRole(u.id, role);
      setUsers((list) => list.map((x) => (x.id === u.id ? updated : x)));
      toast({ title: "Role changed", description: `${u.username} is now ${role}.` });
    } catch (err) {
      failed(err, "Failed to change the role");
    }
  };

  const remove = async () => {
    if (!removing) return;
    try {
      await usersApi.remove(removing.id);
      setUsers((list) => list.filter((x) => x.id !== removing.id));
      toast({ title: "User removed", description: `${removing.username} can no longer sign in.` });
    } catch (err) {
      failed(err, "Failed to remove the user");
    } finally {
      setRemoving(null);
    }
  };

  const load = async () => {
    try {
      setUsers(await usersApi.list());
      setError(null);
    } catch (err) {
      setError(apiErrorMessage(err, "Failed to load users"));
    } finally {
      setLoading(false);
    }
  };

  useEffect(() => {
    if (isAdmin) load();
  }, [isAdmin]);

  return (
    <div className="flex-1 space-y-6 p-8">
      <Breadcrumb>
        <BreadcrumbList>
          <BreadcrumbItem>
            <BreadcrumbLink href="/">Home</BreadcrumbLink>
          </BreadcrumbItem>
          <BreadcrumbSeparator />
          <BreadcrumbItem>
            <BreadcrumbPage>Users</BreadcrumbPage>
          </BreadcrumbItem>
        </BreadcrumbList>
      </Breadcrumb>

      <div className="flex items-start justify-between gap-4">
        <div>
          <h1 className="text-3xl font-bold tracking-tight">Users</h1>
          <p className="text-muted-foreground max-w-2xl">{ROLE_HELP}</p>
        </div>
        {isAdmin && (
          <Button onClick={() => setAddOpen(true)}>
            <UserPlus className="h-4 w-4" />
            Add user
          </Button>
        )}
      </div>
      <AddUserDialog open={addOpen} onOpenChange={setAddOpen} onAdded={(u) => setUsers((list) => [...list, u])} />
      <ResetPasswordDialog user={resetting} onClose={() => setResetting(null)} />
      <AlertDialog open={removing !== null} onOpenChange={(open) => !open && setRemoving(null)}>
        <AlertDialogContent>
          <AlertDialogHeader>
            <AlertDialogTitle>Remove {removing?.username}?</AlertDialogTitle>
            <AlertDialogDescription>
              They are signed out and can't sign in again. Their past command and backup runs keep their name.
            </AlertDialogDescription>
          </AlertDialogHeader>
          <AlertDialogFooter>
            <AlertDialogCancel>Cancel</AlertDialogCancel>
            <AlertDialogAction onClick={remove} className="bg-destructive hover:bg-destructive/90">
              Remove
            </AlertDialogAction>
          </AlertDialogFooter>
        </AlertDialogContent>
      </AlertDialog>

      {!isAdmin ? (
        <p className="text-muted-foreground">Only admins can manage users.</p>
      ) : loading ? (
        <Loader2 className="h-6 w-6 animate-spin text-muted-foreground" />
      ) : error ? (
        <p className="text-sm text-destructive">{error}</p>
      ) : (
        <div className="rounded-lg border overflow-x-auto">
          <table className="w-full text-sm">
            <thead className="bg-muted/50 text-left text-muted-foreground">
              <tr>
                <th className="px-4 py-2 font-medium">Username</th>
                <th className="px-4 py-2 font-medium">Email</th>
                <th className="px-4 py-2 font-medium">Role</th>
                <th className="px-4 py-2 font-medium">Added</th>
                <th className="px-4 py-2" />
              </tr>
            </thead>
            <tbody>
              {users.map((u) => (
                <tr key={u.id} className="border-t">
                  <td className="px-4 py-2 font-medium">
                    {u.username}
                    {u.id === me?.id && <span className="ml-2 text-xs text-muted-foreground">(you)</span>}
                  </td>
                  <td className="px-4 py-2">{u.email}</td>
                  <td className="px-4 py-2">
                    {u.id === me?.id ? (
                      // The hub won't let you change your own role.
                      <Badge className="capitalize">{u.role}</Badge>
                    ) : (
                      <RoleSelect value={u.role} onChange={(r) => changeRole(u, r)} className="h-8 w-32" />
                    )}
                  </td>
                  <td className="px-4 py-2 text-muted-foreground">
                    {u.created_at ? new Date(u.created_at * 1000).toLocaleDateString() : "—"}
                  </td>
                  <td className="px-4 py-2 text-right whitespace-nowrap">
                    {u.id !== me?.id && (
                      <>
                        <Button variant="ghost" size="sm" onClick={() => setResetting(u)}>
                          <KeyRound className="h-4 w-4" />
                          Reset password
                        </Button>
                        <Button variant="ghost" size="sm" className="text-destructive" onClick={() => setRemoving(u)}>
                          <Trash2 className="h-4 w-4" />
                          Remove
                        </Button>
                      </>
                    )}
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      )}
    </div>
  );
}
