// Ce que la consommation d'électricité calcule, sans écran (E08 AD-8).
import type { components } from '../api/schema';
import { debutDe, instantDe, jourDe, voisine, type Periode } from './historique.ts';

export type Energie = components['schemas']['Energie'];

export const cheminEnergie = (periode: Periode, jour: string) => `/energie?periode=${periode}&date=${jour}`;

/** La veille : Enedis publie le lendemain, la journée en cours n'existe jamais. */
export const hier = (maintenant = Date.now()) => voisine('jour', jourDe(maintenant), -1);

export const kwh = (wh: number) => `${(wh / 1000).toLocaleString('fr-FR', { maximumFractionDigits: 1 })} kWh`;

export const euros = (v: number) => `${v.toLocaleString('fr-FR', { minimumFractionDigits: 2, maximumFractionDigits: 2 })} €`;

/** Une barre : une heure, un jour ou un mois de la période. */
export interface Barre {
  /** Instant du début. */
  de: number;
  /** Jour de la maison du début, « AAAA-MM-JJ ». */
  jour: string;
  wh: number | null;
  eur: number | null;
  /** Fini et inconnu : un trou, à montrer. */
  manque: boolean;
}

const HEURE = 3_600_000;

/** Tous les emplacements de la période, ceux à venir compris. */
function debutsDe(e: Energie): number[] {
  const de = Date.parse(e.de);
  if (e.periode === 'jour') {
    // 23 ou 25 heures les jours de changement d'heure.
    return Array.from({ length: Math.round((Date.parse(e.a) - de) / HEURE) }, (_, i) => de + i * HEURE);
  }
  const unite: Periode = e.periode === 'annee' ? 'mois' : 'jour';
  const out: number[] = [];
  for (let j = jourDe(de); instantDe(j) < Date.parse(e.a); j = voisine(unite, j, 1)) out.push(instantDe(j));
  return out;
}

export function barres(e: Energie, maintenant = Date.now()): Barre[] {
  const lues = new Map(e.debuts.map((d, i) => [Date.parse(d), i]));
  const aujourdhui = jourDe(maintenant);
  return debutsDe(e).map((de) => {
    const i = lues.get(de);
    const jour = jourDe(de);
    const wh = i === undefined ? null : e.wh[i] ?? null;
    const fini = e.periode === 'annee' ? debutDe('mois', jour) < debutDe('mois', aujourdhui) : jour < aujourdhui;
    return { de, jour, wh, eur: i === undefined ? null : e.eur[i] ?? null, manque: wh === null && fini };
  });
}

/** Les kWh connus, jour par jour, de réponses par jour (semaine ou mois). */
export function parJour(reponses: Energie[]): Map<string, number> {
  const jours = new Map<string, number>();
  for (const r of reponses) {
    r.debuts.forEach((d, i) => {
      const wh = r.wh[i];
      if (wh !== null && wh !== undefined) jours.set(jourDe(Date.parse(d)), wh);
    });
  }
  return jours;
}

/** Le même jour, un an plus tôt ; le 29 février n'en a pas. */
export function unAnPlusTot(jour: string): string | null {
  const avant = `${Number(jour.slice(0, 4)) - 1}${jour.slice(4)}`;
  return jour.endsWith('-02-29') ? null : avant;
}

export interface Comparaison {
  /** L'an dernier, pour chaque barre, sur les seuls jours connus des deux côtés. */
  avant: (number | null)[];
  /** Sur les seuls jours connus des deux côtés ; null s'il n'y en a aucun. */
  ecartPct: number | null;
  totalAvant: number | null;
}

/** Compare les jours finis de la période à ceux d'il y a un an (E08-REQ-11, 12). */
export function comparer(liste: Barre[], periode: 'mois' | 'annee', cette: Map<string, number>, derniere: Map<string, number>, jusqua: string): Comparaison {
  let ici = 0;
  let la = 0;
  let communs = 0;
  const avant = liste.map((b) => {
    let somme: number | null = null;
    for (let j = b.jour; j <= jusqua && (periode === 'mois' ? j === b.jour : j.slice(0, 7) === b.jour.slice(0, 7)); j = voisine('jour', j, 1)) {
      const autre = unAnPlusTot(j);
      const v = autre === null ? undefined : derniere.get(autre);
      const w = cette.get(j);
      if (v === undefined || w === undefined) continue;
      somme = (somme ?? 0) + v;
      ici += w;
      la += v;
      communs++;
    }
    return somme;
  });
  return { avant, ecartPct: communs && la ? Math.round(((ici - la) / la) * 100) : null, totalAvant: communs ? la : null };
}
