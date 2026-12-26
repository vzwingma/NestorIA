// Page de connexion Google : dans la même page, qui se recharge au retour.
import { codeDeLAdresse } from '../domaine/invites';
import type { Demande } from './navigateur';

const CLE = 'nestor-ia.demande';

export const SITE = globalThis.location.origin;
export const RETOUR = `${SITE}/connexion`;

/** Code d'un invité, lu une fois : il ne reste ni dans l'adresse, ni dans
 *  l'historique (E07 AD-1). */
export function invitationDePage(): string | null {
  const { pathname, hash } = globalThis.location;
  const code = codeDeLAdresse(pathname, hash);
  if (pathname === '/invitation') globalThis.history.replaceState(null, '', '/invitation');
  return code;
}

export function ouvrir(url: string, demande?: Demande): Promise<string | null> {
  if (demande) sessionStorage.setItem(CLE, JSON.stringify(demande));
  globalThis.location.assign(url);
  // La page est quittée : rien ne suit.
  return new Promise(() => undefined);
}

export function retourDePage(): { url: string; demande: Demande } | null {
  const { href, pathname, search } = globalThis.location;
  const demande = sessionStorage.getItem(CLE);
  sessionStorage.removeItem(CLE);
  if (pathname !== '/connexion' || !search) return null;
  // Le code ne reste ni dans l'adresse, ni dans l'historique.
  globalThis.history.replaceState(null, '', '/connexion');
  return demande ? { url: href, demande: JSON.parse(demande) as Demande } : null;
}
