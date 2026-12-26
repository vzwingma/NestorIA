// Page de connexion Google : onglet du navigateur, retour dans l'application.
import * as WebBrowser from 'expo-web-browser';

export interface Demande {
  state: string;
  codeVerifier: string;
}

/** Inviter se fait depuis la version web (E07 AD-7). */
export const SITE = '';
export const invitationDePage = (): string | null => null;

export const RETOUR = 'nestor-ia://connexion';

/** Adresse de retour, ou null si la personne a fermé la page. */
export async function ouvrir(url: string, _demande?: Demande): Promise<string | null> {
  const r = await WebBrowser.openAuthSessionAsync(url, RETOUR);
  return r.type === 'success' ? r.url : null;
}

/** Retour d'une page ouverte avant le chargement : le web seulement. */
export const retourDePage = (): { url: string; demande: Demande } | null => null;
