// Allumé, ouvert : ce que les bandes de l'historique calculent, sans écran (E06 AD-88).
import { instantDe, intervalles, jourDe, type Historique, type Periode, type Point } from './historique.ts';
import type { Equipement } from './types';

const MINUTE = 60_000;
const HEURE = 60 * MINUTE;

export type Genre = 'lumiere' | 'volet' | 'ouverture';

const GENRES: Partial<Record<Equipement['type'], Genre>> = {
  lumiere: 'lumiere', lumiere_switch: 'lumiere', volet: 'volet', capteur_ouverture: 'ouverture',
};
const ORDRE: Genre[] = ['lumiere', 'volet', 'ouverture'];

export const genreDe = (e: Equipement) => GENRES[e.type];

/** Les équipements d'une pièce qui ont une bande : lumières, volets, puis ouvertures. */
export function aBandes(equipements: Equipement[], pieceId: string): Equipement[] {
  return equipements
    .filter((e) => e.pieceId === pieceId && genreDe(e) && e.capacites.includes(genreDe(e) === 'lumiere' ? 'marche' : 'ouvert'))
    .sort((a, b) => ORDRE.indexOf(genreDe(a)!) - ORDRE.indexOf(genreDe(b)!));
}

export interface SeriesDe {
  /** La part du temps allumé ou ouvert. */
  etat: string;
  /** L'intensité ou la position, sur un jour et une semaine seulement. */
  hauteur?: string;
}

export function seriesDe(e: Equipement, periode: Periode): SeriesDe {
  const genre = genreDe(e);
  const etat = `${e.id}.${genre === 'lumiere' ? 'marche' : 'ouvert'}`;
  if (periode === 'mois' || periode === 'annee') return { etat };
  if (genre === 'lumiere' && e.capacites.includes('niveau')) return { etat, hauteur: `${e.id}.niveau` };
  if (genre === 'volet' && e.capacites.includes('position')) return { etat, hauteur: `${e.id}.position` };
  return { etat };
}

/** Les séries par paquets d'une requête, sans séparer celles d'un équipement. */
export function paquets(demandes: SeriesDe[], max: number): string[][] {
  const out: string[][] = [];
  for (const d of demandes) {
    const siennes = d.hauteur ? [d.etat, d.hauteur] : [d.etat];
    const dernier = out.at(-1);
    if (dernier && dernier.length + siennes.length <= max) dernier.push(...siennes);
    else out.push(siennes);
  }
  return out;
}

/** Une bande, en instants ; « haut » de 0 à 1. */
export interface Bande {
  de: number;
  a: number;
  haut: number;
}

/**
 * Les bandes d'une suite d'intervalles. Le premier et le dernier pas d'une
 * bande ne sont remplis que de leur part ; un pas isolé y est centré.
 */
export function bandes(etat: Point[], hauteur?: Point[], genre?: Genre): Bande[] {
  const part = (i: number) => etat[i]?.moy ?? 0;
  const out: Bande[] = [];
  etat.forEach((p, i) => {
    const f = part(i);
    if (f <= 0) return;
    const duree = (p.a - p.de) * Math.min(1, f);
    const avant = part(i - 1) > 0;
    const apres = part(i + 1) > 0;
    let de = p.de;
    if (!avant) de = apres ? p.a - duree : p.de + (p.a - p.de - duree) / 2;
    const a = apres ? p.a : de + duree;
    const h = hauteur?.[i]?.moy;
    // La position d'un volet moyenne aussi le temps fermé du pas.
    const ouvert = genre === 'volet' ? f : 1;
    const haut = h === undefined || h === null ? 1 : Math.min(1, h / 100 / ouvert);
    const dernier = out.at(-1);
    if (dernier && de - dernier.a < MINUTE && Math.abs(dernier.haut - haut) < 0.05) dernier.a = a;
    else out.push({ de, a, haut });
  });
  return out;
}

/** Le pas en cours s'arrête à maintenant : la part donnée par le hub est celle du temps connu. */
export const jusqua = (points: Point[], maintenant: number) => points.map((p) => ({ ...p, a: Math.min(p.a, Math.max(p.de, maintenant)) }));

/** Ce qu'une bande dit à un instant ; rien après maintenant. */
export function etatA(genre: Genre, t: number, etat: Point[], hauteur?: Point[]): string | null {
  const i = etat.findIndex((p) => t >= p.de && t < p.a);
  if (i < 0) return null;
  const moy = etat[i].moy;
  if (moy === null) return 'pas de donnée';
  const [oui, non] = { lumiere: ['Allumée', 'Éteinte'], volet: ['Ouvert', 'Fermé'], ouverture: ['Ouverte', 'Fermée'] }[genre];
  // Comme le dessin : un pas n'est rempli que de sa part.
  if (!bandes(etat, hauteur, genre).some((b) => t >= b.de && t < b.a)) return non;
  const h = hauteur?.[i]?.moy;
  if (h === undefined || h === null) return oui;
  const ouvert = genre === 'volet' ? moy : 1;
  return `${oui} à ${Math.min(100, Math.round(h / ouvert))} %`;
}

/** Temps allumé ou ouvert, trous exclus. */
export const temps = (etat: Point[]) => etat.reduce((n, p) => n + (p.moy ?? 0) * (p.a - p.de), 0);

export function dureeEcrite(ms: number): string {
  if (ms < 10 * MINUTE) return 'moins de 10 min';
  const dix = Math.round(ms / (10 * MINUTE)) * 10;
  const h = Math.floor(dix / 60);
  const min = dix % 60;
  if (!h) return `${min} min`;
  return min ? `${h} h ${min}` : `${h} h`;
}

/** Le texte à droite d'une bande : il dit la même chose que le dessin. */
export function resumeDeBande(genre: Genre, etat: Point[], nombre?: (number | null)[]): string {
  if (etat.every((p) => p.moy === null)) return 'Pas de donnée';
  const t = temps(etat);
  const mot = { lumiere: 'Allumée', volet: 'Ouvert', ouverture: 'Ouverte' }[genre];
  if (t <= 0) return `Pas ${mot.toLowerCase()}`;
  if (genre !== 'ouverture') return `${mot} ${dureeEcrite(t)}`;
  // Seul le hub compte les ouvertures : l'application ne compte pas les bandes.
  const fois = (nombre ?? []).reduce<number>((n, v) => n + (v ?? 0), 0);
  return fois ? `${mot} ${fois} fois, ${dureeEcrite(t)}` : `${mot} ${dureeEcrite(t)}`;
}

/** Les jours d'une semaine, avec leur début et leur fin. */
export function joursDeSemaine(de: number): { de: number; a: number }[] {
  const debuts = Array.from({ length: 8 }, (_, i) => {
    const d = new Date(`${jourDe(de)}T12:00:00Z`);
    d.setUTCDate(d.getUTCDate() + i);
    return instantDe(d.toISOString().slice(0, 10));
  });
  return debuts.slice(0, 7).map((d, i) => ({ de: d, a: debuts[i + 1] }));
}

export interface Barre {
  de: number;
  a: number;
  /** Heures par jour ; null sans donnée. */
  heures: number | null;
}

/** Un mois : des heures par jour. Une année : des heures par jour en moyenne, mois par mois. */
export function barres(h: Historique, serie: Historique['series'][number], maintenant = Date.now()): Barre[] {
  const cle = (t: number) => (h.periode === 'mois' ? jourDe(t) : jourDe(t).slice(0, 7));
  const groupes = new Map<string, Point[]>();
  for (const p of jusqua(intervalles(h, serie), maintenant)) groupes.set(cle(p.de), [...(groupes.get(cle(p.de)) ?? []), p]);
  return [...groupes.values()].map((g) => {
    const connus = g.filter((p) => p.moy !== null);
    // Sur une année, la moyenne par jour se rapporte au temps connu, jour entamé compris.
    const connu = connus.reduce((n, p) => n + (p.a - p.de), 0);
    const heures = h.periode === 'mois' ? temps(connus) / HEURE : (24 * temps(connus)) / connu;
    return { de: g[0].de, a: g.at(-1)!.a, heures: connu > 0 ? heures : null };
  });
}
