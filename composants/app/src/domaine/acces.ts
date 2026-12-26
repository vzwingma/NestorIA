// QR code d'accès provisoire (E06 AD-5) : « nestor-ia:1:<jeton> ».

const PREFIXE = 'nestor-ia:1:';
const JWT = /^[A-Za-z0-9_-]+\.[A-Za-z0-9_-]+\.[A-Za-z0-9_-]+$/;

/** Jeton porté par le code, ou null s'il ne vient pas de NestorIA. */
export function lireCode(contenu: string): string | null {
  const texte = contenu.trim();
  // Saisi à la main : la sortie de « jeton emettre » sans « --qr » convient aussi.
  const jeton = texte.startsWith(PREFIXE) ? texte.slice(PREFIXE.length) : texte;
  return JWT.test(jeton) ? jeton : null;
}

/** Chemin vers la maison : le Wi-Fi, AWS, ou aucun des deux. */
export type Voie = 'locale' | 'distante' | 'aucune';

/** Le hub se reconnaît à sa réponse à « / » sans jeton. Un autre appareil à la
 *  même adresse, sur un Wi-Fi étranger, ne reçoit donc jamais le jeton (AD-15). */
export const estLeHub = (statut: number, corps: { motif?: string }) => statut === 404 && corps.motif === 'introuvable';

/** Local d'abord, sans rien demander (E06-REQ-23). */
export function choisirVoie(a: { hubReconnu: boolean; jeton: boolean; google: boolean }): Voie {
  if (a.hubReconnu && a.jeton) return 'locale';
  return a.google ? 'distante' : 'aucune';
}

/** Après ce délai sans geste, un écran oublié ne lit plus que chaque minute. */
export const INACTIVITE = 10 * 60_000;

/** Délai avant la lecture suivante, en millisecondes (AD-16). */
export function rythme(voie: Voie | null, enRoute: boolean, sansGeste: number): number {
  if (voie !== 'distante') return enRoute ? 1000 : 5000;
  if (sansGeste >= INACTIVITE) return 60_000;
  return enRoute ? 2000 : 10_000;
}

/** Pourquoi la maison ne répond pas (E06-REQ-46, AD-20). */
export type Cause = 'google_requis' | 'compte_inconnu' | 'hub_injoignable' | 'hub_a_mettre_a_jour' | 'sans_reseau' | 'connexion_indisponible' | 'muette';

/** Cause d'une lecture à distance ratée ; « delaiDepasse » : la requête est partie
 *  sans réponse. Statut 0 : elle n'est pas partie, et son motif dit pourquoi. */
export function causeDe(reponse: { statut: number; corps: { motif?: string } } | null, delaiDepasse: boolean): Cause {
  if (!reponse) return delaiDepasse ? 'muette' : 'sans_reseau';
  const motif = reponse.corps.motif;
  if (reponse.statut === 0) return motif as Cause;
  if (motif === 'hub_injoignable' || motif === 'hub_a_mettre_a_jour') return motif;
  // Compte hors du groupe (AWS), ou que le hub ne connaît pas (E05 AD-55).
  return reponse.statut === 403 && (motif === 'role_insuffisant' || motif === 'compte_sans_profil') ? 'compte_inconnu' : 'muette';
}

/** Causes qu'une nouvelle lecture ne change pas : l'application attend un geste.
 *  Chaque refus d'un hub ancien s'écrit sur la carte SD du Pi (E05 AD-22). */
export const attendUnGeste = (cause: Cause | null) => cause === 'hub_a_mettre_a_jour' || cause === 'compte_inconnu';

/** Accès distant : adresses publiques de l'API et de la page de connexion (AD-18). */
export interface Distant {
  api: string;
  connexion: string;
  client: string;
}

export function lireDistant(v: unknown): Distant | null {
  const d = v as Partial<Distant> | null;
  const adresse = (a: unknown) => typeof a === 'string' && /^(https:\/\/|http:\/\/localhost:)/.test(a);
  return d && adresse(d.api) && adresse(d.connexion) && typeof d.client === 'string' && d.client
    ? { api: d.api!, connexion: d.connexion!, client: d.client }
    : null;
}
