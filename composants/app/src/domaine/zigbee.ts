// Carte Zigbee (E06 AD-25) : places des équipements et meilleur lien de chacun.
import type { CarteZigbee, Equipement, Piece } from './types';

export const COORDINATEUR = 'coordinateur';

/** Point en % du plan de l'appartement. */
export interface Point {
  x: number;
  y: number;
}

export interface Lien {
  a: string;
  b: string;
  lqi: number;
}

type Place = NonNullable<Piece['plan']>;

const dansLaPiece = (piece: Place, p: Point): Point => ({
  x: piece.x + (piece.largeur * p.x) / 100,
  y: piece.y + (piece.hauteur * p.y) / 100,
});

/** Places libres essayées, dans l'ordre, pour un équipement sans place. */
const LIBRES: Point[] = [20, 50, 80].flatMap((y) => [20, 50, 80].map((x) => ({ x, y })));

/** La place de chaque équipement de la carte et de la passerelle, sur le plan. */
export function places(carte: CarteZigbee, pieces: Piece[]): Map<string, Point> {
  const out = new Map<string, Point>();
  for (const piece of pieces) {
    if (!piece.plan) continue;
    const ici = carte.pieces.find((p) => p.pieceId === piece.id)?.equipements ?? [];
    const prises: Point[] = ici.flatMap((e) => (e.plan ? [e.plan] : []));
    if (carte.coordinateur?.pieceId === piece.id) {
      out.set(COORDINATEUR, dansLaPiece(piece.plan, carte.coordinateur.plan));
      prises.push(carte.coordinateur.plan);
    }
    for (const e of ici) {
      let p = e.plan;
      if (!p) {
        const ecart = (q: Point) => Math.min(100, ...prises.map((o) => Math.hypot(o.x - q.x, o.y - q.y)));
        p = LIBRES.find((q) => ecart(q) >= 25) ?? [...LIBRES].sort((u, v) => ecart(v) - ecart(u))[0];
        prises.push(p);
      }
      out.set(e.equipementId, dansLaPiece(piece.plan, p));
    }
  }
  return out;
}

/** Les liens entre points connus, un seul par paire : le meilleur des deux sens. */
export function liens(carte: CarteZigbee): Lien[] {
  const cles = new Map<string, string>();
  for (const n of carte.maillage?.noeuds ?? []) {
    if (n.genre === 'coordinateur') cles.set(n.id, COORDINATEUR);
    else if (n.equipementId) cles.set(n.id, n.equipementId);
  }
  const paires = new Map<string, Lien>();
  for (const l of carte.maillage?.liens ?? []) {
    const a = cles.get(l.source);
    const b = cles.get(l.cible);
    if (!a || !b || a === b) continue;
    const paire = a < b ? `${a} ${b}` : `${b} ${a}`;
    if ((paires.get(paire)?.lqi ?? -1) < l.lqi) paires.set(paire, { a, b, lqi: l.lqi });
  }
  return [...paires.values()];
}

/** Au repos, un trait par équipement ; choisi, tous les siens. */
export function liensTraces(tous: Lien[], choisi: string): Lien[] {
  if (choisi) return tous.filter((l) => l.a === choisi || l.b === choisi);
  const traces = new Set<Lien>();
  for (const id of new Set(tous.flatMap((l) => [l.a, l.b]))) {
    if (id === COORDINATEUR) continue;
    const siens = tous.filter((l) => l.a === id || l.b === id);
    traces.add(siens.reduce((meilleur, l) => (l.lqi > meilleur.lqi ? l : meilleur), siens[0]));
  }
  return [...traces];
}

/** Qualité du meilleur lien d'un équipement ; absente s'il n'en a aucun. */
export function meilleurLien(tous: Lien[], id: string): number | undefined {
  const siens = tous.filter((l) => l.a === id || l.b === id).map((l) => l.lqi);
  return siens.length ? Math.max(...siens) : undefined;
}

/**
 * Courbure d'un trait, en pixels : le point de contrôle s'écarte quand le
 * segment passerait sur un autre équipement, pour ne pas le faire croire relié.
 */
export function controle(a: Point, b: Point, autres: Point[], rayon: number): Point | null {
  const dx = b.x - a.x;
  const dy = b.y - a.y;
  const long2 = dx * dx + dy * dy;
  if (!long2) return null;
  let gene = 0;
  for (const p of autres) {
    const t = ((p.x - a.x) * dx + (p.y - a.y) * dy) / long2;
    if (t <= 0.05 || t >= 0.95) continue;
    const ecart = (dx * (p.y - a.y) - dy * (p.x - a.x)) / Math.sqrt(long2);
    if (Math.abs(ecart) < rayon) gene = ecart >= 0 ? -1 : 1;
  }
  if (!gene) return null;
  const long = Math.sqrt(long2);
  const f = (gene * rayon * 3) / long;
  return { x: (a.x + b.x) / 2 - dy * f, y: (a.y + b.y) / 2 + dx * f };
}

export function titreCarte(carte: CarteZigbee): string {
  const tous = carte.pieces.flatMap((p) => p.equipements);
  const repondent = tous.filter((e) => e.disponibilite === 'disponible').length;
  return repondent > 1
    ? `${repondent} équipements Zigbee sur ${tous.length} répondent`
    : `${repondent} équipement Zigbee sur ${tous.length} répond`;
}

/** Nœuds relevés que le hub ne connaît pas. */
export const inconnus = (carte: CarteZigbee): string[] =>
  (carte.maillage?.noeuds ?? []).filter((n) => n.genre === 'inconnu').map((n) => n.id);

/** Nom assez court pour tenir sous un rond de la carte. */
export const nomCourt = (e: Equipement | undefined): string => {
  const nom = e?.nom ?? 'Inconnu';
  if (e?.type === 'bouton') return 'Interrupteur';
  if (nom.startsWith('Prise Veilleuse')) return 'Veilleuse';
  if (nom.startsWith('Fenêtre')) return 'Fenêtre';
  return nom
    .replace('Temp+H ', 'Temp ')
    .replace('Temp Chambre ', 'Temp ')
    .replace('Salle de bain', 'Sdb')
    .replace('Prise Lumière ', 'Prise ')
    .replace('Lumière TV', 'TV');
};
