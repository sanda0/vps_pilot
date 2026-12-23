import { Role } from "@/lib/roles";

// One of the signed-in user's API tokens. The hub never returns the token
// itself here: only its hash is stored.
export interface ApiToken {
  id: number;
  name: string;
  role: Role;
  expires_at: number | null; // unix seconds; null never expires
  last_used_at: number | null;
  created_at: number;
}

// The answer to creating a token, the only one that carries the secret.
export interface CreatedApiToken extends ApiToken {
  token: string;
}

export interface NewApiToken {
  name: string;
  role: Role;
  expires_in_days: number; // 0 never expires
}
