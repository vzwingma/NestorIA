// Les trois profils (E06 AD-61 à AD-66). Le hub décide et refuse ; l'application
// ne montre que ce que la personne peut faire.

export type Role = 'invite' | 'utilisateur' | 'admin';

const RANGS: Record<Role, number> = { invite: 0, utilisateur: 1, admin: 2 };
export const NOMS_ROLES: Record<Role, string> = { invite: 'Invité', utilisateur: 'Utilisateur', admin: 'Administrateur' };

/** Rôle donné par le hub ; null s'il manque ou n'est pas connu. */
export const lireRole = (v: unknown): Role | null => (typeof v === 'string' && Object.hasOwn(RANGS, v) ? (v as Role) : null);

/** Un rôle pas encore lu vaut invité : rien de réservé n'est montré. */
export const suffit = (role: Role | null, minimal: Role) => RANGS[role ?? 'invite'] >= RANGS[minimal];
