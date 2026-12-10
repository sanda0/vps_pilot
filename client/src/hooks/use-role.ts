import { useAtomValue } from "jotai";
import { userAtom } from "@/atoms/user";
import { Role, roleAllows } from "@/lib/roles";

// Whether the signed-in user's role allows what `min` requires.
export function useCan(min: Role): boolean {
  return roleAllows(useAtomValue(userAtom)?.role, min);
}
