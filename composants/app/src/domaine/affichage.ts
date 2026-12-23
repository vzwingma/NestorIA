// Ce que l'écran écrit (E06-REQ-01, 08, 10 ; EXPERIENCE.md).
import type { Alerte, CarteZigbee, Equipement, Groupe, Piece, Statut } from './types';

export const pluriel = (n: number, mot: string) => `${n} ${mot}${n > 1 ? 's' : ''}`;

function resumeVolets(volets: Equipement[]): string {
  const ouverts = volets.filter((v) => v.etat.ouvert).length;
  if (ouverts === 0) return 'Volets fermés';
  if (ouverts === volets.length) return 'Volets ouverts';
  return `${pluriel(ouverts, 'volet')} ${ouverts > 1 ? 'ouverts' : 'ouvert'}`;
}

export const estLumiere = (e: Equipement) => e.type === 'lumiere' || e.type === 'lumiere_switch';
export const aUneTuile = (e: Equipement) => estLumiere(e) || e.type === 'prise' || e.type === 'volet';

export function estCoupeeAuMur(carte: CarteZigbee | undefined, id: string): boolean {
  return !!carte?.pieces.some((p) => p.equipements.some((e) => e.equipementId === id && e.coupeAuMur));
}

export function etatEquipement(e: Equipement, coupee: boolean): string {
  if (coupee) return 'Coupée au mur';
  if (e.disponibilite === 'injoignable') return 'Injoignable';
  if (e.type === 'volet') {
    if (e.mouvement) {
      const recue = e.etat.position;
      return recue === undefined ? `Vers ${e.mouvement.cible} %` : `Vers ${e.mouvement.cible} %, à ${recue} %`;
    }
    const p = e.etat.position;
    if (p === undefined) return 'Inconnu';
    if (p === 0) return 'Fermé';
    return p === 100 ? 'Ouvert' : `Ouvert à ${p} %`;
  }
  if (e.etat.marche === undefined) return 'Inconnu';
  if (!e.etat.marche) return 'Éteinte';
  return e.etat.niveau !== undefined && e.capacites.includes('niveau') ? `Allumée, ${e.etat.niveau} %` : 'Allumée';
}

export const estVolets = (g: Groupe) => g.famille === 'volets';

export function etatGroupe(g: Groupe, equipements: Equipement[]): string {
  const membres = equipements.filter((e) => g.equipementIds.includes(e.id) && !g.indisponibles.includes(e.id));
  if (estVolets(g)) {
    const ouverts = membres.filter((e) => e.etat.ouvert).length;
    if (!g.etat.ouvert) return 'Inconnu';
    if (g.etat.ouvert.mixte) return `${ouverts} sur ${membres.length} ouverts`;
    return g.etat.ouvert.valeur ? 'Ouverts' : 'Fermés';
  }
  const allumes = membres.filter((e) => e.etat.marche).length;
  if (!g.etat.marche) return 'Inconnu';
  if (g.etat.marche.mixte) return `${allumes} sur ${membres.length} allumées`;
  return g.etat.marche.valeur ? 'Allumées' : 'Éteintes';
}

/** Groupes dont tous les membres sont dans la pièce, et groupes à cheval. */
export function groupesDe(groupes: Groupe[], equipements: Equipement[], pieceId: string): Groupe[] {
  return groupes.filter((g) => g.equipementIds.every((id) => equipements.find((e) => e.id === id)?.pieceId === pieceId));
}

export function groupesACheval(groupes: Groupe[], equipements: Equipement[], pieces: Piece[]): Groupe[] {
  return groupes.filter((g) => !pieces.some((p) => groupesDe([g], equipements, p.id).length > 0));
}

/** Une ligne par fait : température, lumières allumées, volets, pannes. */
export function resumePiece(piece: Piece, equipements: Equipement[]): string[] {
  const ici = equipements.filter((e) => e.pieceId === piece.id);
  const lignes: string[] = [];
  if (piece.mesure?.temperature !== undefined) lignes.push(`${piece.mesure.temperature.toLocaleString('fr-FR')}°`);
  const allumees = ici.filter((e) => estLumiere(e) && e.etat.marche && e.disponibilite !== 'injoignable').length;
  if (allumees) lignes.push(`${allumees} allumée${allumees > 1 ? 's' : ''}`);
  const volets = ici.filter((e) => e.type === 'volet');
  if (volets.length) lignes.push(resumeVolets(volets));
  const pannes = ici.filter((e) => e.disponibilite === 'injoignable').length;
  if (pannes) lignes.push(`${pannes} en panne`);
  return lignes;
}

export const statut = (statuts: Statut[], cle: Statut['cle']) => statuts.find((s) => s.cle === cle);

const PHASES: Record<string, string> = {
  petit_matin: 'Petit matin',
  reveil: 'Réveil',
  journee: 'Journée',
  soiree: 'Soirée',
  nuit: 'Nuit',
};
export const nomPhase = (v: unknown) => PHASES[String(v)] ?? 'Phase inconnue';

export type Filtre = 'toutes' | 'erreurs' | 'alertes' | 'terminees';

/** Alertes d'un filtre : une gravité absente ou inconnue compte comme erreur (E06 AD-12). */
export function filtrer(alertes: Alerte[], filtre: Filtre): Alerte[] {
  const ouvertes = alertes.filter((a) => a.etat === 'ouverte');
  const terminees = alertes.filter((a) => a.etat === 'resolue');
  const erreurs = ouvertes.filter((a) => a.gravite !== 'alerte');
  const aSurveiller = ouvertes.filter((a) => a.gravite === 'alerte');
  switch (filtre) {
    case 'erreurs':
      return erreurs;
    case 'alertes':
      return aSurveiller;
    case 'terminees':
      return terminees;
    default:
      return [...erreurs, ...aSurveiller, ...terminees];
  }
}

/** « Hub 0.1.0 du 23/12/2026 » ; une version d'une autre forme telle quelle. */
export function versionLisible(v: string): string {
  const m = /^(\d+\.\d+\.\d+)-(\d{4})(\d{2})(\d{2})-/.exec(v);
  return m ? `Hub ${m[1]} du ${m[4]}/${m[3]}/${m[2]}` : `Hub ${v}`;
}

export const heure = (iso: string) =>
  new Date(iso).toLocaleTimeString('fr-FR', { hour: '2-digit', minute: '2-digit' });
export const jourEtHeure = (iso: string) =>
  `${new Date(iso).toLocaleDateString('fr-FR', { day: '2-digit', month: '2-digit' })} à ${heure(iso)}`;
