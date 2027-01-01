// Vue « Maison » de l'onglet État (E06 AD-21 à AD-23, EXPERIENCE.md).
// L'application n'invente aucun état : messages et heures sont ceux du hub.
import type { Alerte, Equipement, MesureTechnique } from './types';

export type Niveau = 'panne' | 'surveiller' | 'sans' | 'gris' | 'ok';

export interface Constat {
  /** Identifiant de l'équipement, de la passerelle ou de la cible inconnue. */
  id: string;
  niveau: Niveau;
  nom: string;
  texte: string;
  /** Début du problème (ouverture de la fenêtre), sinon heure de l'alerte du hub. */
  depuis?: string;
}

export interface Bilan {
  pannes: number;
  surveiller: number;
}

export interface EtatMaison {
  /** Passerelles injoignables : une cause, comptée une fois (AD-23). */
  passerelles: Constat[];
  /** État de chaque équipement, par identifiant. */
  equipements: Map<string, Constat>;
  /** Ce qui ne va pas, pannes d'abord. */
  soucis: Constat[];
  bilan: Bilan;
}

/** Passerelle d'un protocole, et ce dont elle dépend. */
const SUPPORTS: Record<string, string[]> = {
  deconz: ['deconz'],
  tydom: ['tydom'],
  zigbee2mqtt: ['mosquitto', 'zigbee2mqtt'],
};
const PASSERELLES = [...new Set(Object.values(SUPPORTS).flat())];

const niveauDe = (a: Alerte): Niveau => (a.gravite === 'alerte' ? 'surveiller' : 'panne');
const POIDS: Record<Niveau, number> = { panne: 0, surveiller: 1, sans: 2, gris: 3, ok: 4 };
const trier = (liste: Constat[]) => [...liste].sort((a, b) => POIDS[a.niveau] - POIDS[b.niveau]);

/** Première passerelle injoignable dont dépend ce protocole. */
function causeDe(protocole: string, mesures: MesureTechnique[]): MesureTechnique | undefined {
  return (SUPPORTS[protocole] ?? [])
    .map((cle) => mesures.find((m) => m.cle === cle && m.etat === 'injoignable'))
    .find(Boolean);
}

/** Un équipement, et ce qu'il ajoute au bilan : une ligne par alerte ouverte. */
function lignesDe(e: Equipement, coupee: boolean, alertes: Alerte[], sansAlertes: boolean): Constat[] {
  const siennes = alertes.filter((a) => a.cible?.genre === 'equipement' && a.cible.id === e.id);
  const lignes: Constat[] = siennes.map((a) => ({ id: e.id, nom: e.nom, niveau: niveauDe(a), texte: a.message, depuis: a.depuis ?? a.ouverteLe }));
  if (coupee) return [{ id: e.id, nom: e.nom, niveau: 'gris', texte: 'Coupée au mur' }, ...lignes];
  if (e.disponibilite === 'injoignable' && !lignes.some((l) => l.niveau === 'panne')) {
    lignes.push({ id: e.id, nom: e.nom, niveau: 'panne', texte: sansAlertes ? 'Ne répond pas' : "Injoignable, pas encore d'alerte" });
  }
  if (lignes.length) return trier(lignes);
  if (e.disponibilite === 'inconnue') return [{ id: e.id, nom: e.nom, niveau: 'gris', texte: 'Pas encore de nouvelles' }];
  return [{ id: e.id, nom: e.nom, niveau: 'ok', texte: 'Répond' }];
}

export function bilanDe(lignes: Constat[]): Bilan {
  return {
    pannes: lignes.filter((l) => l.niveau === 'panne').length,
    surveiller: lignes.filter((l) => l.niveau === 'surveiller').length,
  };
}

export function etatMaison(
  equipements: Equipement[],
  alertes: Alerte[],
  mesures: MesureTechnique[],
  coupees: ReadonlySet<string>,
  /** Invité : le hub ne lui donne aucune alerte (AD-64). */
  sansAlertes = false,
): EtatMaison {
  const visees = (id: string) => alertes.filter((a) => a.cible?.genre === 'mesure' && a.cible.id === id);
  // Ce qui dépend d'un support en panne (Zigbee2MQTT de Mosquitto) n'est pas une seconde cause.
  const injoignables = new Set(mesures.filter((m) => m.etat === 'injoignable').map((m) => m.cle as string));
  const muettes = new Set(
    Object.values(SUPPORTS).flatMap((chaine) => chaine.slice(chaine.findIndex((cle) => injoignables.has(cle)) + 1 || chaine.length)),
  );
  const passerelles: Constat[] = mesures
    .filter((m) => PASSERELLES.includes(m.cle) && injoignables.has(m.cle) && !muettes.has(m.cle))
    .map((m) => {
      const a = visees(m.cle)[0];
      return { id: m.cle, nom: m.nom, niveau: 'panne', texte: a?.message ?? `${m.nom} ne répond plus`, depuis: a?.ouverteLe ?? m.depuis };
    });
  const soucis: Constat[] = [...passerelles];
  // Les autres alertes d'une passerelle qui répond.
  for (const cle of PASSERELLES.filter((p) => !injoignables.has(p))) {
    for (const a of visees(cle)) {
      soucis.push({ id: cle, nom: mesures.find((m) => m.cle === cle)?.nom ?? cle, niveau: niveauDe(a), texte: a.message, depuis: a.ouverteLe });
    }
  }
  const etats = new Map<string, Constat>();
  for (const e of equipements) {
    if (causeDe(e.protocole, mesures)) {
      etats.set(e.id, { id: e.id, nom: e.nom, niveau: 'sans', texte: 'Sans nouvelles' });
      continue;
    }
    const lignes = lignesDe(e, coupees.has(e.id), alertes, sansAlertes);
    etats.set(e.id, lignes[0]);
    soucis.push(...lignes.filter((l) => l.niveau === 'panne' || l.niveau === 'surveiller'));
  }
  // Une alerte sur un équipement que l'application ne connaît pas ne se perd pas.
  for (const a of alertes) {
    if (a.cible?.genre === 'equipement' && !etats.has(a.cible.id)) {
      soucis.push({ id: a.cible.id, nom: 'Équipement inconnu', niveau: niveauDe(a), texte: a.message, depuis: a.ouverteLe });
    }
  }
  return { passerelles, equipements: etats, soucis: trier(soucis), bilan: bilanDe(soucis) };
}

/** Bilan d'un écran qui montre aussi les alertes (AD-91) : celles que la vue
 *  Maison ne compte pas (NAS, Raspberry Pi, hub) s'y ajoutent. */
export function bilanAvecAlertes({ bilan }: EtatMaison, alertes: Alerte[]): Bilan {
  const ailleurs = alertes
    .filter((a) => a.cible?.genre !== 'equipement' && !(a.cible?.genre === 'mesure' && PASSERELLES.includes(a.cible.id)))
    .map(niveauDe);
  return {
    pannes: bilan.pannes + ailleurs.filter((n) => n === 'panne').length,
    surveiller: bilan.surveiller + ailleurs.filter((n) => n === 'surveiller').length,
  };
}

const accorder = (n: number, mot: string) => `${n} ${mot}${n > 1 ? 's' : ''}`;

export function texteBilan({ pannes, surveiller }: Bilan): string {
  const parts = [];
  if (pannes) parts.push(accorder(pannes, 'panne'));
  if (surveiller) parts.push(`${surveiller} ${surveiller > 1 ? 'points' : 'point'} à surveiller`);
  return parts.join(', ') || 'Tout va bien';
}

/** Une pièce prend l'état le plus grave de ses équipements, et l'écrit. */
export function etatPiece(pieceId: string, equipements: Equipement[], etat: EtatMaison): { niveau: Niveau; texte: string } {
  const ici = new Set(equipements.filter((e) => e.pieceId === pieceId).map((e) => e.id));
  const { pannes, surveiller } = bilanDe(etat.soucis.filter((s) => ici.has(s.id)));
  if (pannes || surveiller) {
    const parts = [];
    if (pannes) parts.push(accorder(pannes, 'panne'));
    if (surveiller) parts.push(`${surveiller} à surveiller`);
    return { niveau: pannes ? 'panne' : 'surveiller', texte: parts.join(', ') };
  }
  const etats = [...ici].map((id) => etat.equipements.get(id)!);
  if (etats.some((x) => x.niveau === 'sans')) return { niveau: 'sans', texte: 'Sans nouvelles' };
  // Aucun équipement ne répond : « Tout va bien » serait inventé (AD-22).
  if (etats.length && etats.every((x) => x.niveau === 'gris')) {
    const textes = new Set(etats.map((x) => x.texte));
    return { niveau: 'gris', texte: textes.size === 1 ? etats[0].texte : 'Pas encore de nouvelles' };
  }
  return { niveau: 'ok', texte: 'Tout va bien' };
}

export interface LigneEquipement {
  constat: Constat;
  type: Equipement['type'];
}

/** Les équipements d'une pièce, ceux qui ne vont pas d'abord. */
export const lignesDePiece = (pieceId: string, equipements: Equipement[], etat: EtatMaison): LigneEquipement[] =>
  lignesDEquipements(equipements.filter((e) => e.pieceId === pieceId), etat);

/** L'état de ces équipements, ceux qui ne vont pas d'abord. */
export function lignesDEquipements(equipements: Equipement[], etat: EtatMaison): LigneEquipement[] {
  const lignes = equipements.flatMap((e) => {
    const principal = etat.equipements.get(e.id)!;
    const soucis = etat.soucis.filter((x) => x.id === e.id);
    // « Coupée au mur » reste dit, avec les alertes encore ouvertes (AD-22).
    const tous = principal.niveau === 'panne' || principal.niveau === 'surveiller' ? soucis : [principal, ...soucis];
    return tous.map((constat) => ({ constat, type: e.type }));
  });
  return lignes.sort((a, b) => POIDS[a.constat.niveau] - POIDS[b.constat.niveau]);
}

/** Ce que la panne d'une passerelle emporte avec elle. */
export function detailPasserelle(cle: string, equipements: Equipement[]): string {
  const n = equipements.filter((e) => SUPPORTS[e.protocole]?.includes(cle)).length;
  return n > 1 ? `${n} équipements sont sans nouvelles.` : `${n} équipement est sans nouvelles.`;
}

/** La télévision : éteinte n'est pas une panne. */
export function etatPlayer(mesures: MesureTechnique[] | undefined): Constat | null {
  const base = { id: 'player', nom: 'Player Freebox' };
  if (!mesures) return { ...base, niveau: 'gris', texte: 'Pas encore lu' };
  const player = mesures.find((m) => m.cle === 'player');
  if (!player) return null;
  const ligne = (niveau: Niveau, texte: string): Constat => ({ ...base, nom: player.nom, niveau, texte });
  if (mesures.some((m) => m.cle === 'freebox' && m.etat === 'injoignable')) return ligne('sans', 'Sans nouvelles');
  if (!player.etat) return ligne('gris', 'Pas encore de nouvelles');
  return player.etat === 'injoignable' ? ligne('gris', 'Éteint ou en veille') : ligne('ok', 'Répond');
}
