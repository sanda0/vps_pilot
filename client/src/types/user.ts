import { Role } from "@/lib/roles";

// A dashboard user as the hub's admin-only /users API returns it.
export interface DashboardUser {
  id: number;
  username: string;
  email: string;
  role: Role;
  created_at: number; // unix seconds
}

export interface NewUser {
  username: string;
  email: string;
  password: string;
  role: Role;
}
