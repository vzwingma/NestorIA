// Les règles des notifications côté téléphone (E06 AD-46, AD-47), sans Android.

export type Choix = 'activees' | 'coupees' | 'plus-tard';
export type Permission = 'accordee' | 'refusee' | 'a-demander';

/** Ce que le téléphone garde : son identifiant auprès du hub et son choix. */
export interface Inscription {
  id: string;
  choix?: Choix;
  adresse?: string;
  inscritLe?: number;
}

/** Les familles du hub, aussi canaux Android (AD-42). */
export const CANAUX = [
  { id: 'ouvertures', nom: 'Ouvertures', son: true },
  { id: 'pannes', nom: 'Pannes', son: true },
  { id: 'a_surveiller', nom: 'À surveiller', son: false },
] as const;

const SEMAINE = 7 * 24 * 3600 * 1000;

/** Réinscription quand l'adresse change, et une fois par semaine. */
export function aRenouveler(i: Inscription, adresse: string, maintenant: number): boolean {
  return i.choix === 'activees' && (i.adresse !== adresse || !i.inscritLe || maintenant - i.inscritLe >= SEMAINE);
}

/** La carte n'est proposée que si le hub sait envoyer, et tant qu'on n'a pas répondu. */
export const proposerCarte = (reglees: boolean, i: Inscription | null) => reglees && !!i && !i.choix;

export function etatDesNotifications(i: Inscription | null, permission: Permission): string {
  if (i?.choix !== 'activees') return 'coupées';
  return permission === 'accordee' ? 'activées' : 'refusées par Android';
}

/** L'alerte d'une notification appuyée, quelle que soit la place où Android la met. */
export function alerteDe(...donnees: unknown[]): string | undefined {
  for (const d of donnees) {
    const id = (d as { alerteId?: unknown } | null | undefined)?.alerteId;
    if (typeof id === 'string' && id) return id;
  }
  return undefined;
}

/** Application à l'écran, une alerte ne s'affiche pas (E06 AD-47) : l'onglet
 *  Alertes la montre. L'essai, sans alerte, est demandé pour être vu. */
export const afficheeALEcran = (...donnees: unknown[]) => !alerteDe(...donnees);
