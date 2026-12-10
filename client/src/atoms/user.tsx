import {atom} from 'jotai'
import { Role } from '@/lib/roles'

export interface User {
  id: number;
  email: string;
  username: string;
  role: Role;
}

export const userAtom = atom<User | null>(null)