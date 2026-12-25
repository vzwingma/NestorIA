// Invités par QR code (E07) : durées, lien du QR code et phrases.
import type { components } from '../api/schema';

export type Invite = components['schemas']['Invite'];
export type InviteEtCode = components['schemas']['InviteEtCode'];

/** Durées d'un accès, en jours (AD-5). */
export const DUREES = [
  { jours: 1, nom: '1 jour' },
  { jours: 3, nom: '3 jours' },
  { jours: 7, nom: '1 semaine' },
  { jours: 30, nom: '1 mois' },
] as const;
export type Jours = (typeof DUREES)[number]['jours'];

/** « Reste à la maison », proposé coché jusqu'à une semaine (AD-6). */
export const presentParDefaut = (jours: Jours) => jours <= 7;

export const REPERE_MAX = 30;

/** Adresse du QR code : après « # », le code n'est envoyé ni au site ni à ses
 *  journaux (AD-1). */
export const lienInvitation = (site: string, code: string) => `${site}/invitation#${code}`;

/** Code porté par l'adresse de la page, ou null. */
export function codeDeLAdresse(chemin: string, fragment: string): string | null {
  const code = fragment.replace(/^#/, '');
  return chemin === '/invitation' && /^[\w-]+\.[\w-]+\.[\w-]+$/.test(code) ? code : null;
}

/** Temps restant, « 4:07 » ; null une fois le code périmé. */
export function reste(fin: string, maintenant: number): string | null {
  const s = Math.ceil((Date.parse(fin) - maintenant) / 1000);
  return s > 0 ? `${Math.floor(s / 60)}:${String(s % 60).padStart(2, '0')}` : null;
}

export const enCours = (i: Invite) => i.etat === 'attendu' || i.etat === 'actif';

/** Un invité retiré ne reste dans la liste que pour confirmer le geste qu'on
 *  vient de faire ; le hub, lui, le garde 30 jours (E07 AD-4). */
export const aMontrer = (invites: Invite[], retiresIci: ReadonlySet<string>) =>
  invites.filter((i) => i.etat !== 'retire' || retiresIci.has(i.id));

/** « ven. 26 décembre à 18:32 » */
export const dateDeFin = (iso: string) => {
  const d = new Date(iso);
  const jour = d.toLocaleDateString('fr-FR', { weekday: 'short', day: 'numeric', month: 'long' });
  return `${jour} à ${d.toLocaleTimeString('fr-FR', { hour: '2-digit', minute: '2-digit' })}`;
};

export function etatInvite(i: Invite): string {
  switch (i.etat) {
    case 'attendu':
      return `Pas encore relié, jusqu'au ${dateDeFin(i.finLe)}`;
    case 'actif':
      return `Relié, jusqu'au ${dateDeFin(i.finLe)}`;
    case 'retire':
      return 'Retiré';
    default:
      return `Terminé le ${dateDeFin(i.finLe)}`;
  }
}

export const nomInvite = (i: Invite) => i.repere || 'Invité';

/** Pourquoi l'accès n'a pas été donné ; « encore » : le même code peut resservir. */
export function echecDEchange(r: { statut: number; corps: { motif?: string } } | null): { phrase: string; encore: boolean } {
  if (r?.corps.motif === 'code_invalide') return { phrase: "Ce QR code a déjà servi ou n'est plus valable. Demandez-en un nouveau.", encore: false };
  if (r?.corps.motif === 'hub_injoignable') return { phrase: "La maison n'est pas connectée à internet. Réessayez dans un instant.", encore: true };
  return { phrase: "La maison n'a pas répondu. Réessayez, ou demandez un nouveau QR code.", encore: true };
}
