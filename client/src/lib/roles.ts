// Dashboard user roles, ordered: an admin can do everything an operator can,
// and an operator everything a viewer can. The hub enforces them (403); the
// dashboard only hides what the signed-in user's role can't use.
export type Role = "admin" | "operator" | "viewer";

export const ROLES: Role[] = ["admin", "operator", "viewer"];

const rank: Record<Role, number> = { viewer: 1, operator: 2, admin: 3 };

export function roleAllows(have: Role | undefined, min: Role): boolean {
  return have !== undefined && have in rank && rank[have] >= rank[min];
}
